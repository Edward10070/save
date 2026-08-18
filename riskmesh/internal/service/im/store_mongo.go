package im

import (
	"context"
	"errors"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/riskmesh/riskmesh/pkg/mongostore"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type MongoRepository struct {
	client        *mongostore.Client
	conversations *mongostore.Repository[Conversation]
	buckets       *mongostore.Repository[MessageBucket]
	idempotency   *mongostore.Repository[MessageIdempotency]
	readCursors   *mongostore.Repository[ReadCursor]
	groups        *mongostore.Repository[Group]
	groupMembers  *mongostore.Repository[GroupMember]
	migrations    *mongostore.Repository[imStorageMigration]
}

type imStorageMigration struct {
	ID          string    `bson:"_id"`
	CompletedAt time.Time `bson:"completedAt"`
}

func NewMongoRepository(ctx context.Context, uri, database string) (*MongoRepository, error) {
	client, err := mongostore.New(ctx, mongostore.Config{URI: uri, Database: database, ServerSelectionTimeout: 5 * time.Second, ConnectTimeout: 5 * time.Second, MaxPoolSize: 300, MinPoolSize: 20, RetryWrites: true})
	if err != nil {
		return nil, err
	}
	repository := &MongoRepository{
		client:        client,
		conversations: mongostore.Collection[Conversation](client, "im_conversations"),
		buckets:       mongostore.Collection[MessageBucket](client, "im_message_buckets"),
		idempotency:   mongostore.Collection[MessageIdempotency](client, "im_message_idempotency"),
		readCursors:   mongostore.Collection[ReadCursor](client, "im_read_cursors"),
		groups:        mongostore.Collection[Group](client, "im_groups"),
		groupMembers:  mongostore.Collection[GroupMember](client, "im_group_members"),
		migrations:    mongostore.Collection[imStorageMigration](client, "im_storage_migrations"),
	}
	if err := repository.ensureIndexes(ctx); err != nil {
		_ = client.Close(ctx)
		return nil, err
	}
	if err := repository.migrateLegacyMessages(ctx); err != nil {
		_ = client.Close(ctx)
		return nil, err
	}
	return repository, nil
}

func (r *MongoRepository) ensureIndexes(ctx context.Context) error {
	if err := mongostore.CreateIndexes(ctx, r.conversations.Collection(), []mongo.IndexModel{
		{Keys: bson.D{{Key: "conversationId", Value: 1}}, Options: options.Index().SetUnique(true)},
		{Keys: bson.D{{Key: "participantKey", Value: 1}}, Options: options.Index().SetUnique(true)},
		{Keys: bson.D{{Key: "participantA", Value: 1}, {Key: "updatedAt", Value: -1}, {Key: "conversationId", Value: -1}}},
		{Keys: bson.D{{Key: "participantB", Value: 1}, {Key: "updatedAt", Value: -1}, {Key: "conversationId", Value: -1}}},
		{Keys: bson.D{{Key: "participantIds", Value: 1}, {Key: "updatedAt", Value: -1}, {Key: "conversationId", Value: -1}}},
	}); err != nil {
		return err
	}
	if err := mongostore.CreateIndexes(ctx, r.buckets.Collection(), []mongo.IndexModel{
		{Keys: bson.D{{Key: "conversationId", Value: 1}, {Key: "bucketNo", Value: 1}}, Options: options.Index().SetUnique(true)},
		{Keys: bson.D{{Key: "conversationId", Value: 1}, {Key: "firstSeq", Value: 1}, {Key: "lastSeq", Value: 1}}},
		{Keys: bson.D{{Key: "conversationId", Value: 1}, {Key: "messages.messageId", Value: 1}}},
	}); err != nil {
		return err
	}
	if err := mongostore.CreateIndexes(ctx, r.idempotency.Collection(), []mongo.IndexModel{
		{Keys: bson.D{{Key: "conversationId", Value: 1}, {Key: "clientMessageId", Value: 1}}, Options: options.Index().SetUnique(true)},
	}); err != nil {
		return err
	}
	if err := mongostore.CreateIndexes(ctx, r.readCursors.Collection(), []mongo.IndexModel{
		{Keys: bson.D{{Key: "conversationId", Value: 1}, {Key: "userId", Value: 1}}, Options: options.Index().SetUnique(true)},
		{Keys: bson.D{{Key: "conversationId", Value: 1}, {Key: "lastReadSeq", Value: -1}}},
	}); err != nil {
		return err
	}
	if err := mongostore.CreateIndexes(ctx, r.groups.Collection(), []mongo.IndexModel{
		{Keys: bson.D{{Key: "groupId", Value: 1}}, Options: options.Index().SetUnique(true)},
		{Keys: bson.D{{Key: "updatedAt", Value: -1}, {Key: "groupId", Value: -1}}},
	}); err != nil {
		return err
	}
	return mongostore.CreateIndexes(ctx, r.groupMembers.Collection(), []mongo.IndexModel{
		{Keys: bson.D{{Key: "groupId", Value: 1}, {Key: "userId", Value: 1}}, Options: options.Index().SetUnique(true)},
		{Keys: bson.D{{Key: "userId", Value: 1}, {Key: "joinedAt", Value: -1}, {Key: "groupId", Value: -1}}},
	})
}

func (r *MongoRepository) GetOrCreateConversation(ctx context.Context, value Conversation) (Conversation, error) {
	if value.ConversationID == "" || value.ParticipantKey == "" {
		return Conversation{}, ErrInvalidConversation
	}
	if value.CreatedAt.IsZero() {
		value.CreatedAt = time.Now().UTC()
	}
	if value.UpdatedAt.IsZero() {
		value.UpdatedAt = value.CreatedAt
	}
	result, err := r.conversations.FindOneAndUpdate(ctx, bson.M{"participantKey": value.ParticipantKey}, bson.M{"$setOnInsert": value}, options.FindOneAndUpdate().SetUpsert(true).SetReturnDocument(options.After).SetProjection(bson.M{"messages": 0}))
	if err != nil {
		return Conversation{}, mapMongoIMError(err, ErrInvalidConversation)
	}
	return result, nil
}

func (r *MongoRepository) GetConversation(ctx context.Context, conversationID string) (Conversation, error) {
	value, err := r.conversations.FindOne(ctx, bson.M{"conversationId": conversationID}, options.FindOne().SetProjection(bson.M{"messages": 0}))
	if mongostore.IsNotFound(err) {
		return Conversation{}, ErrConversationNotFound
	}
	return value, err
}

func (r *MongoRepository) CreateGroup(ctx context.Context, value Group, members []GroupMember) error {
	if err := value.Validate(); err != nil {
		return err
	}
	if err := r.groups.InsertOne(ctx, value); err != nil {
		return mapMongoIMError(err, ErrGroupAlreadyExists)
	}
	for _, member := range members {
		if err := r.groupMembers.InsertOne(ctx, member); err != nil {
			if mongostore.IsDuplicate(err) {
				continue
			}
			return err
		}
	}
	return nil
}

func (r *MongoRepository) GetGroup(ctx context.Context, groupID string) (Group, error) {
	value, err := r.groups.FindOne(ctx, bson.M{"groupId": groupID})
	if mongostore.IsNotFound(err) {
		return Group{}, ErrGroupNotFound
	}
	return value, err
}

func (r *MongoRepository) UpdateGroup(ctx context.Context, value Group) error {
	if err := value.Validate(); err != nil {
		return err
	}
	result, err := r.groups.ReplaceOne(ctx, bson.M{"groupId": value.GroupID}, value)
	if err != nil {
		return err
	}
	if result.MatchedCount == 0 {
		return ErrGroupNotFound
	}
	return nil
}

func (r *MongoRepository) ListGroups(ctx context.Context, userID, next string, limit int) (GroupPage, error) {
	limit = normalizeIMLimit(limit)
	refs, err := r.groupMembers.Find(ctx, bson.M{"userId": userID}, options.Find().SetSort(bson.D{{Key: "joinedAt", Value: -1}}).SetLimit(1001))
	if err != nil {
		return GroupPage{}, err
	}
	ids := make([]string, 0, len(refs))
	seen := make(map[string]struct{}, len(refs))
	for _, ref := range refs {
		if _, ok := seen[ref.GroupID]; !ok {
			seen[ref.GroupID] = struct{}{}
			ids = append(ids, ref.GroupID)
		}
	}
	if len(ids) == 0 {
		return GroupPage{Items: []Group{}}, nil
	}
	items, err := r.groups.Find(ctx, bson.M{"groupId": bson.M{"$in": ids}}, options.Find().SetSort(bson.D{{Key: "updatedAt", Value: -1}, {Key: "groupId", Value: -1}}))
	if err != nil {
		return GroupPage{}, err
	}
	if next != "" {
		value, cursorErr := decodeCursor(next)
		if cursorErr != nil {
			return GroupPage{}, cursorErr
		}
		filtered := items[:0]
		for _, item := range items {
			if item.UpdatedAt.Before(value.Time) || (item.UpdatedAt.Equal(value.Time) && item.GroupID < value.ID) {
				filtered = append(filtered, item)
			}
		}
		items = filtered
	}
	page := GroupPage{Items: items}
	if len(items) > limit {
		page.NextCursor = encodeCursor(cursor{Time: items[limit-1].UpdatedAt, ID: items[limit-1].GroupID})
		page.Items = items[:limit]
	}
	return page, nil
}

func (r *MongoRepository) ListGroupMembers(ctx context.Context, groupID string) ([]GroupMember, error) {
	if _, err := r.GetGroup(ctx, groupID); err != nil {
		return nil, err
	}
	return r.groupMembers.Find(ctx, bson.M{"groupId": groupID}, options.Find().SetSort(bson.D{{Key: "role", Value: 1}, {Key: "joinedAt", Value: 1}}))
}

func (r *MongoRepository) AddGroupMembers(ctx context.Context, groupID string, members []GroupMember) error {
	if _, err := r.GetGroup(ctx, groupID); err != nil {
		return err
	}
	for _, member := range members {
		err := r.groupMembers.InsertOne(ctx, member)
		if err != nil && !mongostore.IsDuplicate(err) {
			return err
		}
		if err == nil {
			if _, updateErr := r.groups.UpdateOne(ctx, bson.M{"groupId": groupID}, bson.M{"$inc": bson.M{"memberCount": 1}, "$set": bson.M{"updatedAt": time.Now().UTC()}}); updateErr != nil {
				return updateErr
			}
		}
	}
	return nil
}

func (r *MongoRepository) RemoveGroupMember(ctx context.Context, groupID, userID string) error {
	member, err := r.groupMembers.FindOne(ctx, bson.M{"groupId": groupID, "userId": userID})
	if mongostore.IsNotFound(err) {
		return ErrGroupNotFound
	}
	if err != nil {
		return err
	}
	if member.Role == "OWNER" {
		return ErrGroupOwnerRequired
	}
	if err := r.groupMembers.DeleteOne(ctx, bson.M{"groupId": groupID, "userId": userID}); err != nil {
		return err
	}
	if err := r.readCursors.DeleteOne(ctx, bson.M{"conversationId": "gcnv_" + groupID, "userId": userID}); err != nil {
		return err
	}
	_, err = r.groups.UpdateOne(ctx, bson.M{"groupId": groupID}, bson.M{"$inc": bson.M{"memberCount": -1}, "$set": bson.M{"updatedAt": time.Now().UTC()}})
	return err
}

func (r *MongoRepository) ListConversations(ctx context.Context, userID, next string, limit int) (ConversationPage, error) {
	filter := bson.M{"$or": bson.A{bson.M{"participantA": userID}, bson.M{"participantB": userID}}}
	if next != "" {
		value, err := decodeCursor(next)
		if err != nil {
			return ConversationPage{}, err
		}
		filter["$and"] = bson.A{bson.M{"$or": bson.A{bson.M{"updatedAt": bson.M{"$lt": value.Time}}, bson.M{"updatedAt": value.Time, "conversationId": bson.M{"$lt": value.ID}}}}}
	}
	limit = normalizeIMLimit(limit)
	items, err := r.conversations.Find(ctx, filter, options.Find().SetProjection(bson.M{"messages": 0}).SetSort(bson.D{{Key: "updatedAt", Value: -1}, {Key: "conversationId", Value: -1}}).SetLimit(int64(limit+1)))
	if err != nil {
		return ConversationPage{}, err
	}
	if err := r.hydrateConversationPreviews(ctx, items); err != nil {
		return ConversationPage{}, err
	}
	page := ConversationPage{Items: items}
	if len(items) > limit {
		page.NextCursor = encodeCursor(cursor{Time: items[limit-1].UpdatedAt, ID: items[limit-1].ConversationID})
		page.Items = items[:limit]
	}
	return page, nil
}

// ListConversationUpdates returns direct-conversation summaries in ascending
// update order. The result is intentionally metadata-only: message bodies are
// fetched later with the conversation sequence cursor.
func (r *MongoRepository) ListConversationUpdates(ctx context.Context, userID, next string, limit int) (ConversationPage, error) {
	filter := bson.M{"$or": bson.A{bson.M{"participantA": userID}, bson.M{"participantB": userID}}}
	if next != "" {
		value, err := decodeCursor(next)
		if err != nil {
			return ConversationPage{}, err
		}
		filter["$and"] = bson.A{bson.M{"$or": bson.A{
			bson.M{"updatedAt": bson.M{"$gt": value.Time}},
			bson.M{"updatedAt": value.Time, "conversationId": bson.M{"$gt": value.ID}},
		}}}
	}
	limit = normalizeIMLimit(limit)
	items, err := r.conversations.Find(ctx, filter,
		options.Find().SetProjection(bson.M{"messages": 0}).SetSort(bson.D{{Key: "updatedAt", Value: 1}, {Key: "conversationId", Value: 1}}).SetLimit(int64(limit+1)))
	if err != nil {
		return ConversationPage{}, err
	}
	if err := r.hydrateConversationPreviews(ctx, items); err != nil {
		return ConversationPage{}, err
	}
	return paginateUpdateConversations(items, limit), nil
}

// ListGroupUpdates joins from the actor's membership index to group metadata.
// This avoids materializing a potentially million-entry $in list in the
// application or in a MongoDB command document. The result is still only
// bounded group metadata; message bodies are fetched by sequence later.
func (r *MongoRepository) ListGroupUpdates(ctx context.Context, userID, next string, limit int) (GroupPage, error) {
	limit = normalizeIMLimit(limit)
	pipeline := mongo.Pipeline{
		bson.D{{Key: "$match", Value: bson.D{{Key: "userId", Value: userID}}}},
		bson.D{{Key: "$lookup", Value: bson.D{
			{Key: "from", Value: r.groups.Collection().Name()},
			{Key: "localField", Value: "groupId"},
			{Key: "foreignField", Value: "groupId"},
			{Key: "as", Value: "group"},
		}}},
		bson.D{{Key: "$unwind", Value: "$group"}},
		bson.D{{Key: "$replaceWith", Value: "$group"}},
	}
	if next != "" {
		value, err := decodeCursor(next)
		if err != nil {
			return GroupPage{}, err
		}
		groupID := strings.TrimPrefix(value.ID, "gcnv_")
		pipeline = append(pipeline, bson.D{{
			Key: "$match",
			Value: bson.M{"$or": bson.A{
				bson.M{"updatedAt": bson.M{"$gt": value.Time}},
				bson.M{"updatedAt": value.Time, "groupId": bson.M{"$gt": groupID}},
			}},
		}})
	}
	pipeline = append(pipeline,
		bson.D{{Key: "$sort", Value: bson.D{{Key: "updatedAt", Value: 1}, {Key: "groupId", Value: 1}}}},
		bson.D{{Key: "$limit", Value: int64(limit + 1)}},
	)
	result, err := r.groups.Collection().Aggregate(ctx, pipeline)
	if err != nil {
		return GroupPage{}, err
	}
	defer result.Close(ctx)
	items := make([]Group, 0, limit+1)
	if err := result.All(ctx, &items); err != nil {
		return GroupPage{}, err
	}
	page := GroupPage{Items: items}
	if len(items) > limit {
		last := items[limit-1]
		page.NextCursor = encodeCursor(cursor{Time: last.UpdatedAt, ID: "gcnv_" + last.GroupID})
		page.Items = items[:limit]
	}
	return page, nil
}

// hydrateConversationPreviews upgrades conversations written before the
// bounded preview fields existed. It touches only the requested page and
// reads the single bucket containing each conversation's last sequence, so a
// large account never causes a full-history scan.
func (r *MongoRepository) hydrateConversationPreviews(ctx context.Context, items []Conversation) error {
	conditions := make(bson.A, 0)
	for _, value := range items {
		if value.LastMessageSeq <= 0 || value.LastMessagePreview != "" {
			continue
		}
		conditions = append(conditions, bson.M{"conversationId": value.ConversationID, "bucketNo": messagePartitionNumber(value.LastMessageSeq)})
	}
	if len(conditions) == 0 {
		return nil
	}
	buckets, err := r.buckets.Find(ctx, bson.M{"$or": conditions}, options.Find().SetProjection(bson.M{"conversationId": 1, "messages": 1}))
	if err != nil {
		return err
	}
	byConversation := make(map[string]MessageBucket, len(buckets))
	for _, bucket := range buckets {
		byConversation[bucket.ConversationID] = bucket
	}
	updates := make([]mongo.WriteModel, 0, len(conditions))
	for index := range items {
		value := &items[index]
		if value.LastMessageSeq <= 0 || value.LastMessagePreview != "" {
			continue
		}
		bucket, ok := byConversation[value.ConversationID]
		if !ok {
			continue
		}
		var last Message
		for _, candidate := range bucket.Messages {
			if candidate.ServerSeq == value.LastMessageSeq {
				last = candidate
				break
			}
		}
		if last.MessageID == "" {
			continue
		}
		value.LastMessagePreview = messagePreview(last)
		value.LastMessageType = last.Type
		value.LastMessageDeleted = last.Status == MessageStatusRetracted || last.Deleted
		updates = append(updates, mongo.NewUpdateOneModel().SetFilter(bson.M{
			"conversationId": value.ConversationID,
			"lastMessageSeq": value.LastMessageSeq,
			"$or":            bson.A{bson.M{"lastMessagePreview": ""}, bson.M{"lastMessagePreview": bson.M{"$exists": false}}},
		}).SetUpdate(bson.M{"$set": bson.M{
			"lastMessagePreview": value.LastMessagePreview,
			"lastMessageType":    value.LastMessageType,
			"lastMessageDeleted": value.LastMessageDeleted,
		}}))
	}
	if len(updates) == 0 {
		return nil
	}
	_, err = r.conversations.Collection().BulkWrite(ctx, updates, options.BulkWrite().SetOrdered(false))
	return err
}

// AppendMessage allocates the sequence and appends to a bounded message
// bucket in one transaction. A client idempotency record is written in the
// same transaction, so a process crash cannot leave a consumed sequence
// without a durable message or create a second message on retry.
func (r *MongoRepository) AppendMessage(ctx context.Context, value Message) (Message, error) {
	if err := value.Validate(); err != nil {
		return Message{}, err
	}
	if value.CreatedAt.IsZero() {
		value.CreatedAt = time.Now().UTC()
	}
	value.NormalizeForStorage()
	var result Message
	err := r.client.WithTransaction(ctx, func(sc mongo.SessionContext) error {
		if value.ClientMessageID != "" {
			existing, findErr := r.idempotency.FindOne(sc, bson.M{"_id": messageIdempotencyKey(value.ConversationID, value.ClientMessageID)})
			if findErr == nil {
				result, findErr = r.getMessageByPointer(sc, existing)
				if findErr != nil {
					return findErr
				}
				return nil
			}
			if !mongostore.IsNotFound(findErr) {
				return findErr
			}
		}

		conversation, findErr := r.conversations.FindOneAndUpdate(sc,
			bson.M{"conversationId": value.ConversationID},
			bson.M{"$inc": bson.M{"lastMessageSeq": 1}, "$set": bson.M{"lastMessageAt": value.CreatedAt, "lastMessagePreview": messagePreview(value), "lastMessageType": value.Type, "lastMessageDeleted": false, "updatedAt": value.CreatedAt}},
			options.FindOneAndUpdate().SetReturnDocument(options.After).SetProjection(bson.M{"messages": 0}))
		if mongostore.IsNotFound(findErr) {
			return ErrConversationNotFound
		}
		if findErr != nil {
			return findErr
		}
		value.ServerSeq = conversation.LastMessageSeq
		bucketNo := messagePartitionNumber(value.ServerSeq)
		now := value.CreatedAt
		_, findErr = r.buckets.FindOneAndUpdate(sc,
			bson.M{"conversationId": value.ConversationID, "bucketNo": bucketNo},
			bson.D{
				{Key: "$setOnInsert", Value: bson.M{"_id": messagePartitionKey(value.ConversationID, bucketNo), "conversationId": value.ConversationID, "bucketNo": bucketNo, "createdAt": now}},
				{Key: "$set", Value: bson.M{"updatedAt": now}},
				{Key: "$min", Value: bson.M{"firstSeq": value.ServerSeq}},
				{Key: "$max", Value: bson.M{"lastSeq": value.ServerSeq}},
				{Key: "$push", Value: bson.M{"messages": value}},
			},
			options.FindOneAndUpdate().SetUpsert(true).SetReturnDocument(options.After).SetProjection(bson.M{"messages": bson.M{"$slice": -1}}))
		if findErr != nil {
			return findErr
		}
		if value.ClientMessageID != "" {
			if findErr := r.idempotency.InsertOne(sc, MessageIdempotency{Key: messageIdempotencyKey(value.ConversationID, value.ClientMessageID), ConversationID: value.ConversationID, ClientMessageID: value.ClientMessageID, MessageID: value.MessageID, ServerSeq: value.ServerSeq, BucketNo: bucketNo, CreatedAt: now}); findErr != nil {
				return findErr
			}
		}
		result = value
		return nil
	})
	if err == nil {
		return result, nil
	}
	if value.ClientMessageID != "" && isMongoDuplicate(err) {
		existing, findErr := r.idempotency.FindOne(ctx, bson.M{"_id": messageIdempotencyKey(value.ConversationID, value.ClientMessageID)})
		if findErr == nil {
			return r.getMessageByPointer(ctx, existing)
		}
	}
	return Message{}, mapMongoIMError(err, ErrDuplicateMessage)
}

func (r *MongoRepository) GetMessage(ctx context.Context, conversationID, messageID string) (Message, error) {
	bucket, err := r.buckets.FindOne(ctx, bson.M{"conversationId": conversationID, "messages.messageId": messageID})
	if mongostore.IsNotFound(err) {
		return Message{}, ErrMessageNotFound
	}
	if err != nil {
		return Message{}, err
	}
	for _, value := range bucket.Messages {
		if value.MessageID == messageID {
			if value.Status == "" {
				value.Status = MessageStatusSent
			}
			return value, nil
		}
	}
	return Message{}, ErrMessageNotFound
}

func (r *MongoRepository) getMessageByPointer(ctx context.Context, pointer MessageIdempotency) (Message, error) {
	bucket, err := r.buckets.FindOne(ctx, bson.M{"_id": messagePartitionKey(pointer.ConversationID, pointer.BucketNo), "messages.messageId": pointer.MessageID})
	if mongostore.IsNotFound(err) {
		return Message{}, ErrMessageNotFound
	}
	if err != nil {
		return Message{}, err
	}
	value, ok := findBucketMessage(bucket.Messages, pointer.MessageID)
	if !ok {
		return Message{}, ErrMessageNotFound
	}
	return value, nil
}

func (r *MongoRepository) RetractMessage(ctx context.Context, conversationID, messageID, actorID string, at time.Time) (Message, error) {
	if at.IsZero() {
		at = time.Now().UTC()
	}
	bucket, err := r.buckets.FindOne(ctx, bson.M{"conversationId": conversationID, "messages.messageId": messageID})
	if mongostore.IsNotFound(err) {
		return Message{}, ErrMessageNotFound
	}
	if err != nil {
		return Message{}, err
	}
	current, found := findBucketMessage(bucket.Messages, messageID)
	if !found {
		return Message{}, ErrMessageNotFound
	}
	if current.Status == MessageStatusRetracted || current.Deleted {
		current.Status = MessageStatusRetracted
		return current, nil
	}
	updated, err := r.buckets.FindOneAndUpdate(ctx,
		bson.M{"_id": bucket.BucketKey, "messages": bson.M{"$elemMatch": bson.M{"messageId": messageID, "status": bson.M{"$ne": MessageStatusRetracted}}}},
		bson.M{"$set": bson.M{
			"messages.$.status":           MessageStatusRetracted,
			"messages.$.deleted":          true,
			"messages.$.retractedBy":      actorID,
			"messages.$.retractedAt":      at,
			"messages.$.updatedAt":        at,
			"messages.$.body":             "",
			"messages.$.content":          MessageContent{},
			"messages.$.mentions":         nil,
			"messages.$.replyToMessageId": "",
		}},
		options.FindOneAndUpdate().SetReturnDocument(options.After).SetProjection(bson.M{"messages": bson.M{"$elemMatch": bson.M{"messageId": messageID}}}))
	if err == nil {
		value, ok := findBucketMessage(updated.Messages, messageID)
		if !ok {
			return Message{}, ErrMessageNotFound
		}
		value.Status = MessageStatusRetracted
		_, _ = r.conversations.UpdateOne(ctx,
			bson.M{"conversationId": conversationID, "lastMessageSeq": value.ServerSeq},
			bson.M{"$set": bson.M{"lastMessagePreview": "消息已撤回", "lastMessageType": value.Type, "lastMessageDeleted": true, "updatedAt": at}})
		return value, nil
	}
	if !mongostore.IsNotFound(err) {
		return Message{}, err
	}
	existing, getErr := r.GetMessage(ctx, conversationID, messageID)
	if getErr == nil && (existing.Status == MessageStatusRetracted || existing.Deleted) {
		existing.Status = MessageStatusRetracted
		return existing, nil
	}
	if getErr != nil {
		return Message{}, getErr
	}
	return Message{}, ErrMessageNotFound
}

func (r *MongoRepository) ListMessages(ctx context.Context, conversationID string, beforeSeq, afterSeq int64, limit int) (MessagePage, error) {
	limit = normalizeIMLimit(limit)
	forward := afterSeq > 0
	conditions := bson.A{bson.M{"conversationId": conversationID}}
	if beforeSeq > 0 {
		conditions = append(conditions, bson.M{"firstSeq": bson.M{"$lt": beforeSeq}})
	}
	if afterSeq > 0 {
		conditions = append(conditions, bson.M{"lastSeq": bson.M{"$gt": afterSeq}})
	}
	filter := conditions[0]
	if len(conditions) > 1 {
		filter = bson.M{"$and": conditions}
	}
	direction := -1
	if forward {
		direction = 1
	}
	bucketLimit := int64(limit/int(MessagePartitionSize) + 3)
	buckets, err := r.buckets.Find(ctx, filter, options.Find().SetSort(bson.D{{Key: "bucketNo", Value: direction}}).SetLimit(bucketLimit))
	if err != nil {
		return MessagePage{}, err
	}
	if len(buckets) == 0 {
		if _, conversationErr := r.GetConversation(ctx, conversationID); errors.Is(conversationErr, ErrConversationNotFound) {
			return MessagePage{}, ErrConversationNotFound
		} else if conversationErr != nil {
			return MessagePage{}, conversationErr
		}
	}
	items := make([]Message, 0, len(buckets)*int(MessagePartitionSize))
	for _, bucket := range buckets {
		for _, value := range bucket.Messages {
			if beforeSeq > 0 && value.ServerSeq >= beforeSeq {
				continue
			}
			if afterSeq > 0 && value.ServerSeq <= afterSeq {
				continue
			}
			items = append(items, value)
		}
	}
	sort.Slice(items, func(left, right int) bool {
		if forward {
			return items[left].ServerSeq < items[right].ServerSeq
		}
		return items[left].ServerSeq > items[right].ServerSeq
	})
	page := MessagePage{Items: items}
	if len(items) > limit {
		page.NextCursor = strconv.FormatInt(items[limit-1].ServerSeq, 10)
		page.Items = items[:limit]
	}
	if !forward {
		for left, right := 0, len(page.Items)-1; left < right; left, right = left+1, right-1 {
			page.Items[left], page.Items[right] = page.Items[right], page.Items[left]
		}
	}
	return page, nil
}

func (r *MongoRepository) CountUnreadMessages(ctx context.Context, conversationID, userID string, afterSeq int64) (int, error) {
	pipeline := mongo.Pipeline{
		bson.D{{Key: "$match", Value: bson.D{{Key: "conversationId", Value: conversationID}, {Key: "lastSeq", Value: bson.D{{Key: "$gt", Value: afterSeq}}}}}},
		bson.D{{Key: "$unwind", Value: "$messages"}},
		bson.D{{Key: "$match", Value: bson.D{
			{Key: "messages.serverSeq", Value: bson.D{{Key: "$gt", Value: afterSeq}}},
			{Key: "messages.senderUserId", Value: bson.D{{Key: "$ne", Value: userID}}},
			{Key: "messages.deleted", Value: bson.D{{Key: "$ne", Value: true}}},
		}}},
		bson.D{{Key: "$count", Value: "count"}},
	}
	rows, err := r.buckets.Collection().Aggregate(ctx, pipeline)
	if err != nil {
		return 0, err
	}
	defer rows.Close(ctx)
	var values []struct {
		Count int `bson:"count"`
	}
	if err := rows.All(ctx, &values); err != nil {
		return 0, err
	}
	if len(values) == 0 {
		return 0, nil
	}
	return values[0].Count, nil
}

func (r *MongoRepository) MarkRead(ctx context.Context, value ReadCursor) (ReadCursor, error) {
	if value.UpdatedAt.IsZero() {
		value.UpdatedAt = time.Now().UTC()
	}
	result, err := r.readCursors.FindOneAndUpdate(ctx, bson.M{"conversationId": value.ConversationID, "userId": value.UserID, "$or": bson.A{bson.M{"lastReadSeq": bson.M{"$lte": value.LastReadSeq}}, bson.M{"lastReadSeq": bson.M{"$exists": false}}}}, bson.M{"$set": value}, options.FindOneAndUpdate().SetUpsert(true).SetReturnDocument(options.After))
	if err == nil {
		return result, nil
	}
	if mongostore.IsNotFound(err) {
		return r.GetReadCursor(ctx, value.ConversationID, value.UserID)
	}
	return ReadCursor{}, err
}

func (r *MongoRepository) GetReadCursor(ctx context.Context, conversationID, userID string) (ReadCursor, error) {
	value, err := r.readCursors.FindOne(ctx, bson.M{"conversationId": conversationID, "userId": userID})
	if mongostore.IsNotFound(err) {
		return ReadCursor{ConversationID: conversationID, UserID: userID}, nil
	}
	return value, err
}

func (r *MongoRepository) MaxReadSequence(ctx context.Context, conversationID, excludeUserID string) (int64, error) {
	value, err := r.readCursors.FindOne(ctx,
		bson.M{"conversationId": conversationID, "userId": bson.M{"$ne": excludeUserID}},
		options.FindOne().SetSort(bson.D{{Key: "lastReadSeq", Value: -1}}).SetProjection(bson.M{"lastReadSeq": 1}))
	if mongostore.IsNotFound(err) {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	return value.LastReadSeq, nil
}

func (r *MongoRepository) getMessageBucket(ctx context.Context, conversationID string, bucketNo int64) (MessageBucket, error) {
	value, err := r.buckets.FindOne(ctx, bson.M{"conversationId": conversationID, "bucketNo": bucketNo})
	if mongostore.IsNotFound(err) {
		return MessageBucket{}, ErrConversationNotFound
	}
	return value, err
}

func (r *MongoRepository) Ping(ctx context.Context) error  { return r.client.Ping(ctx) }
func (r *MongoRepository) Close(ctx context.Context) error { return r.client.Close(ctx) }

func findBucketMessage(items []Message, messageID string) (Message, bool) {
	for _, value := range items {
		if value.MessageID == messageID {
			if value.Status == "" {
				value.Status = MessageStatusSent
			}
			return value, true
		}
	}
	return Message{}, false
}

// migrateLegacyMessages folds both previous schemas into bounded buckets. The
// marker makes the scan a one-time startup operation; all writes are also
// idempotent so multiple replicas can safely race during the first rollout.
func (r *MongoRepository) migrateLegacyMessages(ctx context.Context) error {
	const migrationID = "im-message-buckets-v2"
	if _, err := r.migrations.FindOne(ctx, bson.M{"_id": migrationID}); err == nil {
		return nil
	} else if !mongostore.IsNotFound(err) {
		return err
	}

	legacy := mongostore.Collection[Message](r.client, "im_messages")
	items, err := legacy.Find(ctx, bson.M{}, options.Find().SetSort(bson.D{{Key: "conversationId", Value: 1}, {Key: "serverSeq", Value: 1}}))
	if err != nil {
		return err
	}
	for _, value := range items {
		if err := r.migrateLegacyMessage(ctx, value); err != nil {
			return err
		}
	}

	legacyConversations, err := r.conversations.Find(ctx, bson.M{"messages.0": bson.M{"$exists": true}})
	if err != nil {
		return err
	}
	for _, conversation := range legacyConversations {
		sort.Slice(conversation.Messages, func(left, right int) bool {
			return conversation.Messages[left].ServerSeq < conversation.Messages[right].ServerSeq
		})
		for _, value := range conversation.Messages {
			if err := r.migrateLegacyMessage(ctx, value); err != nil {
				return err
			}
		}
		if _, err := r.conversations.UpdateOne(ctx, bson.M{"conversationId": conversation.ConversationID}, bson.M{"$unset": bson.M{"messages": ""}}); err != nil {
			return err
		}
	}
	if err := r.migrations.InsertOne(ctx, imStorageMigration{ID: migrationID, CompletedAt: time.Now().UTC()}); err != nil && !mongostore.IsDuplicate(err) {
		return err
	}
	return nil
}

func (r *MongoRepository) migrateLegacyMessage(ctx context.Context, value Message) error {
	if value.MessageID == "" || value.ConversationID == "" || value.ServerSeq <= 0 {
		return nil
	}
	if value.CreatedAt.IsZero() {
		value.CreatedAt = time.Now().UTC()
	}
	bucketNo := messagePartitionNumber(value.ServerSeq)
	_, err := r.buckets.UpdateOne(ctx,
		bson.M{"conversationId": value.ConversationID, "bucketNo": bucketNo, "messages": bson.M{"$not": bson.M{"$elemMatch": bson.M{"messageId": value.MessageID}}}},
		bson.D{
			{Key: "$setOnInsert", Value: bson.M{"_id": messagePartitionKey(value.ConversationID, bucketNo), "conversationId": value.ConversationID, "bucketNo": bucketNo, "createdAt": value.CreatedAt}},
			{Key: "$push", Value: bson.M{"messages": value}},
			{Key: "$min", Value: bson.M{"firstSeq": value.ServerSeq}},
			{Key: "$max", Value: bson.M{"lastSeq": value.ServerSeq, "updatedAt": value.UpdatedAt}},
		},
	)
	if err != nil {
		return err
	}
	if _, err := r.conversations.UpdateOne(ctx, bson.M{"conversationId": value.ConversationID, "$or": bson.A{
		bson.M{"lastMessageSeq": bson.M{"$lte": value.ServerSeq}},
		bson.M{"lastMessageSeq": bson.M{"$exists": false}},
	}}, bson.D{
		{Key: "$max", Value: bson.M{"lastMessageSeq": value.ServerSeq, "lastMessageAt": value.CreatedAt, "updatedAt": value.UpdatedAt}},
		{Key: "$set", Value: bson.M{"lastMessagePreview": messagePreview(value), "lastMessageType": value.Type, "lastMessageDeleted": value.Status == MessageStatusRetracted || value.Deleted}},
	}); err != nil {
		return err
	}
	if value.ClientMessageID != "" {
		err := r.idempotency.InsertOne(ctx, MessageIdempotency{Key: messageIdempotencyKey(value.ConversationID, value.ClientMessageID), ConversationID: value.ConversationID, ClientMessageID: value.ClientMessageID, MessageID: value.MessageID, ServerSeq: value.ServerSeq, BucketNo: bucketNo, CreatedAt: value.CreatedAt})
		if err != nil && !mongostore.IsDuplicate(err) {
			return err
		}
	}
	return nil
}

func isMongoDuplicate(err error) bool {
	return mongostore.IsDuplicate(err)
}

func mapMongoIMError(err, duplicate error) error {
	if isMongoDuplicate(err) {
		return duplicate
	}
	return err
}
