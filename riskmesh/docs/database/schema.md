# Database baseline

## MongoDB

MongoDB stores business facts and coordination state. The local Compose setup
uses a single-node replica set so Change Streams and transactional outbox flows
can be verified during development; it is not a production HA topology.

Core collections include `users`, `roles`, `connectors`, `accounts`,
`portfolios`, `instrument_registry`, `risk_rules`, `incidents`,
`incident_events`, `rooms`, `messages`, `acknowledgements`,
`notification_deliveries`, `call_sessions`, `audit_events`, and
`outbox_events`.

User Service uses unique `userId`, `username`, and sparse `email` indexes, plus
an `accountType/status/createdAt` list index. Roles use unique `roleId` and
`name` indexes. Cursor pagination uses `createdAt + userId`.

## IM collections

The IM data model is conversation-partitioned:

- `im_conversations`: one small metadata document per `participantKey`. It owns
  `lastMessageSeq` and never grows with chat history.
- `im_message_buckets`: bounded message arrays keyed by
  `{conversationId, bucketNo}`. Each bucket contains at most 32 messages and
  remains safely below MongoDB's 16 MB document limit.
- `im_message_idempotency`: one durable pointer per
  `{conversationId, clientMessageId}` containing `messageId`, `serverSeq`, and
  `bucketNo`; retries are safe across gateway and service replicas.
- `im_read_cursors`: one monotonic read cursor per participant and conversation.
- `im_groups` and `im_group_members`: group metadata and membership. Group
  update polling joins the actor's membership index to `im_groups`; it does
  not build a per-member message fanout record.
- `im_messages`: legacy migration source only. New reads and writes use buckets.

Message pagination filters bounded buckets by sequence range. MongoDB
transactions cover sequence allocation, bucket append, and idempotency
recording, so a crash cannot expose a consumed sequence without its message.

## InfluxDB, Redis, and MinIO

InfluxDB stores short-retention market and risk time series. Redis stores
sessions, presence, rate limits, WebSocket routing metadata, and short-lived
hot state. MinIO stores raw archives, attachments, recordings, exports, and
replay datasets.

## Storage access and cache consistency

Services create one `pkg/mongostore.Client` per process and derive typed
repositories from it. User reads use `pkg/cache` with L1 in-process memory,
L2 Redis, and MongoDB as the source of truth. Redis Pub/Sub invalidates L1
entries across replicas; mutations use pre-delete, database mutation,
post-delete, and delayed delete. Cache failures do not make database writes
fail.
