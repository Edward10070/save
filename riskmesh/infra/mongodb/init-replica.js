// Local development only. A single-node replica set keeps MongoDB Change Streams
// available without pretending this is a production HA topology.
try {
  rs.status();
} catch (e) {
  rs.initiate({
    _id: "rs0",
    members: [{ _id: 0, host: "mongodb:27017" }]
  });
}

let primaryReady = false;
for (let attempt = 0; attempt < 60; attempt++) {
  try {
    const hello = db.hello();
    if (hello.isWritablePrimary === true || hello.ismaster === true) {
      primaryReady = true;
      break;
    }
  } catch (e) {
    // The replica set is still electing its single primary.
  }
  sleep(500);
}
if (!primaryReady) throw new Error("MongoDB replica set primary did not become writable");

const database = db.getSiblingDB("riskmesh");
const collections = [
  "users", "connectors", "accounts", "portfolios", "instrument_registry", "risk_rules",
  "roles", "incidents", "incident_events", "oncall_schedules", "rooms", "messages",
  "im_conversations", "im_messages", "im_message_buckets", "im_message_idempotency",
  "im_read_cursors", "acknowledgements", "notification_deliveries", "call_sessions",
  "audit_events", "outbox_events"
];

collections.forEach(function (name) {
  if (!database.getCollectionNames().includes(name)) database.createCollection(name);
});

database.users.createIndex({ userId: 1 }, { unique: true });
database.users.createIndex({ username: 1 }, { unique: true });
const userIndexes = database.users.getIndexes();
const existingEmailIndex = userIndexes.find(function (index) { return index.name === "email_1"; });
const existingEmailFilter = existingEmailIndex && existingEmailIndex.partialFilterExpression;
const hasExpectedEmailFilter = existingEmailFilter && existingEmailFilter.email && existingEmailFilter.email.$exists === true;
if (existingEmailIndex && !hasExpectedEmailFilter) database.users.dropIndex("email_1");
database.users.createIndex({ email: 1 }, { unique: true, partialFilterExpression: { email: { $exists: true } } });
database.users.createIndex({ accountType: 1, status: 1, createdAt: -1 });
database.roles.createIndex({ roleId: 1 }, { unique: true });
database.roles.createIndex({ name: 1 }, { unique: true });
database.incidents.createIndex({ incidentId: 1 }, { unique: true });
database.incidents.createIndex({ status: 1, updatedAt: -1 });
database.incident_events.createIndex({ incidentId: 1, sequence: 1 }, { unique: true });
database.messages.createIndex({ roomId: 1, serverSeq: 1 }, { unique: true });
database.messages.createIndex({ clientMessageId: 1 }, { unique: true, sparse: true });
database.im_conversations.createIndex({ conversationId: 1 }, { unique: true });
database.im_conversations.createIndex({ participantKey: 1 }, { unique: true });
database.im_conversations.createIndex({ participantA: 1, updatedAt: -1 });
database.im_conversations.createIndex({ participantB: 1, updatedAt: -1 });
database.im_messages.createIndex({ conversationId: 1, serverSeq: 1 }, { unique: true });
database.im_messages.createIndex({ conversationId: 1, clientMessageId: 1 }, { unique: true, partialFilterExpression: { clientMessageId: { $exists: true } } });
database.im_messages.createIndex({ conversationId: 1, createdAt: -1 });
database.im_message_buckets.createIndex({ conversationId: 1, bucketNo: 1 }, { unique: true });
database.im_message_idempotency.createIndex({ conversationId: 1, clientMessageId: 1 }, { unique: true });
database.im_read_cursors.createIndex({ conversationId: 1, userId: 1 }, { unique: true });
database.audit_events.createIndex({ createdAt: -1 });
database.outbox_events.createIndex({ aggregateId: 1, eventId: 1 }, { unique: true });
database.outbox_events.createIndex({ status: 1, createdAt: 1 });
