# IM architecture

IM supports direct and group conversations. Direct messages are delivered in
real time over WebSocket. Group messages use a pull-based sequence protocol so
a large group does not create one Kafka/WebSocket delivery task per member.

## Message lifecycle

```text
WebSocket client
      |
      v
im-gateway -- IMSendMessageRequested --> Kafka: im.commands
      ^                                      |
      |                                      v
      +---- IMMessageSent / IMMessageRetracted / IMMessageRejected -- im-service
                                             |
                                             v
                                      MongoDB durable state
```

`im-gateway` owns WebSocket sessions and does not persist business messages.
`im-service` is the source of truth: it validates user permissions through
`user-service`, atomically allocates the per-conversation `serverSeq`, appends
to a bounded conversation bucket, records client message idempotency, stores
read cursors, and emits the result to `im.events`.

For a direct conversation, the gateway consumes the event and routes the full
message to the two participant connections. For a group conversation, the
gateway deliberately skips member delivery. The durable write emits one
conversation change, and clients periodically call
`GET /api/v1/im/conversations/updates?cursor=...` to receive bounded metadata
(`conversationId`, `lastMessageSeq`, preview and unread count). They then call
`GET .../messages?afterSeq=...` to fetch the missing range. Group delivery is
therefore O(1) at write time and O(number of active polling clients) at read
time, with a bounded eventual-consistency delay (currently three seconds in
the browser client).

The update cursor is exclusive and ordered by `(updatedAt, conversationId)`.
An empty cursor creates a current-end snapshot, so login does not replay the
entire history. Message bodies never enter the update feed.

## Client recovery

The browser client treats WebSocket data as an untrusted, lossy transport:

- Incoming frames and messages are shape/size checked. Invalid messages are
  quarantined and never rendered or written to IndexedDB.
- A direct-message `serverSeq` jump triggers a bounded `afterSeq` recovery
  request. Group clients use the same pull path continuously, so a missed
  notification is recovered without member fan-out.
- Outgoing messages are written to an IndexedDB `outbox` before transport.
  The same `clientMessageId` is retried with backoff after disconnects or lost
  acknowledgements; server-side idempotency prevents duplicates. Explicit
  rejection removes the outbox record and marks the local message failed.
- WebSocket reconnect uses exponential backoff with jitter and browser online
  events. Pending control frames are bounded and replayed after reconnect.

Kafka-disabled local mode keeps a direct service fallback for development.
Production and clustered deployments enable Kafka so the WebSocket request
path is non-blocking and the IM processor can scale independently.

## Message contract

All transports use the same normalized `Message` envelope. `type` supports:

- `TEXT`, `VOICE`, `IMAGE`, `VIDEO`, `RICH_TEXT`, and `QUOTE` for normal messages.
- `SYSTEM_NOTICE`, `FRIEND_REQUEST`, `FRIEND_ACCEPTED`, and
  `SYSTEM_NOTIFICATION` for system notifications.

`content` carries type-specific data, `mentions` carries validated `@` ranges,
and `replyToMessageId`/`content.quote` carries quote metadata. Notification
types require a SYSTEM account and the `PermissionSystemNoticeSend` permission.
Normal messages can be sent by normal, internal, admin, or system accounts
subject to the user-service messaging policy.

Media URLs and optional thumbnails must be HTTP(S) URLs; media dimensions,
duration, and size cannot be negative. Mention ranges are bounded by the
message text, and a quote must reference an existing message in the same
conversation. The service enriches a quote with the referenced sender and
preview before it is persisted.

The server allocates a strictly increasing `serverSeq` per conversation inside
the Mongo transaction that appends to the bounded message bucket. Retries with
the same `clientMessageId` return the original message and do not consume a
new sequence. Retraction is a logical transition to `RETRACTED`: the message
ID and `serverSeq` remain stable, but the visible content is cleared. Direct
retractions are pushed to both participants; group retractions are observed
through the same sequence update and pull path as group messages.

## Read state

Read state is represented by a monotonic per-conversation, per-user cursor in
`im_read_cursors`. `GET messages` derives `read` from the
cursor and each message's `serverSeq`; `POST .../read` advances the cursor and
the WebSocket `READ` command follows the same Kafka command path when Kafka is
enabled. Cursor updates never move backwards and are capped at the current
conversation sequence. Direct read receipts remain real-time. Group read
state is queried by the active client through `/peer-read`, so group read
receipts do not create another member fanout.

## Independent modules

Market, IM, and outbound AI calling are separate process entrypoints. Their
business packages expose lifecycle/health contracts and inject connectors,
repositories, providers, and event publishers. This allows a module to run
alone, while Kafka partition keys, MongoDB indexes, stateless gateways, and
consumer groups provide the cluster boundary when all modules run together.
