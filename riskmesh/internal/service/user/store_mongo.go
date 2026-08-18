package user

import (
	"context"
	"time"

	"github.com/riskmesh/riskmesh/pkg/mongostore"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type MongoRepository struct {
	client     *mongostore.Client
	users      *mongostore.Repository[User]
	roles      *mongostore.Repository[Role]
	friends    *mongostore.Repository[Friend]
	migrations *mongostore.Repository[userStorageMigration]
}

func NewMongoRepository(ctx context.Context, uri, database string) (*MongoRepository, error) {
	client, err := mongostore.New(ctx, mongostore.Config{URI: uri, Database: database, ServerSelectionTimeout: 5 * time.Second, ConnectTimeout: 5 * time.Second, MaxPoolSize: 200, MinPoolSize: 10, RetryWrites: true})
	if err != nil {
		return nil, err
	}
	repository := &MongoRepository{
		client:     client,
		users:      mongostore.Collection[User](client, "users"),
		roles:      mongostore.Collection[Role](client, "roles"),
		friends:    mongostore.Collection[Friend](client, "friendships"),
		migrations: mongostore.Collection[userStorageMigration](client, "user_storage_migrations"),
	}
	if err := repository.migrateLegacyUsers(ctx); err != nil {
		_ = client.Close(ctx)
		return nil, err
	}
	if err := repository.migrateUserEmailIndex(ctx); err != nil {
		_ = client.Close(ctx)
		return nil, err
	}
	if err := repository.migrateLegacyRoles(ctx); err != nil {
		_ = client.Close(ctx)
		return nil, err
	}
	if err := repository.ensureIndexes(ctx); err != nil {
		_ = client.Close(ctx)
		return nil, err
	}
	if err := repository.repairLegacyRoleLabels(ctx); err != nil {
		_ = client.Close(ctx)
		return nil, err
	}
	if err := repository.EnsureBuiltinRoles(ctx); err != nil {
		_ = client.Close(ctx)
		return nil, err
	}
	return repository, nil
}

func (r *MongoRepository) ensureIndexes(ctx context.Context) error {
	if err := mongostore.CreateIndexes(ctx, r.users.Collection(), []mongo.IndexModel{
		{Keys: bson.D{{Key: "userId", Value: 1}}, Options: options.Index().SetUnique(true)},
		{Keys: bson.D{{Key: "username", Value: 1}}, Options: options.Index().SetUnique(true)},
		{Keys: bson.D{{Key: "email", Value: 1}}, Options: options.Index().SetUnique(true).SetPartialFilterExpression(bson.M{"email": bson.M{"$exists": true}})},
		{Keys: bson.D{{Key: "accountType", Value: 1}, {Key: "status", Value: 1}, {Key: "createdAt", Value: -1}, {Key: "userId", Value: -1}}},
	}); err != nil {
		return err
	}
	if err := mongostore.CreateIndexes(ctx, r.friends.Collection(), []mongo.IndexModel{
		{Keys: bson.D{{Key: "userA", Value: 1}, {Key: "userB", Value: 1}}, Options: options.Index().SetUnique(true)},
		{Keys: bson.D{{Key: "userA", Value: 1}, {Key: "createdAt", Value: -1}}},
		{Keys: bson.D{{Key: "userB", Value: 1}, {Key: "createdAt", Value: -1}}},
	}); err != nil {
		return err
	}
	return mongostore.CreateIndexes(ctx, r.roles.Collection(), []mongo.IndexModel{
		{Keys: bson.D{{Key: "roleId", Value: 1}}, Options: options.Index().SetUnique(true)},
		{Keys: bson.D{{Key: "name", Value: 1}}, Options: options.Index().SetUnique(true)},
	})
}

func (r *MongoRepository) Create(ctx context.Context, value User) error {
	err := r.users.InsertOne(ctx, value)
	return mapMongoError(err, ErrUserAlreadyExists)
}

func (r *MongoRepository) Get(ctx context.Context, userID string) (User, error) {
	value, err := r.users.FindOne(ctx, bson.M{"userId": userID})
	if mongostore.IsNotFound(err) {
		return User{}, ErrUserNotFound
	}
	return value, err
}

func (r *MongoRepository) GetByUsername(ctx context.Context, username string) (User, error) {
	value, err := r.users.FindOne(ctx, bson.M{"username": username})
	if mongostore.IsNotFound(err) {
		return User{}, ErrUserNotFound
	}
	return value, err
}

func (r *MongoRepository) List(ctx context.Context, optionsValue ListOptions) (UserPage, error) {
	filter := bson.M{}
	if optionsValue.AccountType != "" {
		filter["accountType"] = optionsValue.AccountType
	}
	if optionsValue.Status != "" {
		filter["status"] = optionsValue.Status
	}
	if optionsValue.Cursor != "" {
		cursor, err := decodeCursor(optionsValue.Cursor)
		if err != nil {
			return UserPage{}, err
		}
		filter["$or"] = bson.A{
			bson.M{"createdAt": bson.M{"$lt": cursor.CreatedAt}},
			bson.M{"createdAt": cursor.CreatedAt, "userId": bson.M{"$lt": cursor.UserID}},
		}
	}
	limit := normalizeLimit(optionsValue.Limit)
	items, err := r.users.Find(ctx, filter, options.Find().SetSort(bson.D{{Key: "createdAt", Value: -1}, {Key: "userId", Value: -1}}).SetLimit(int64(limit+1)))
	if err != nil {
		return UserPage{}, err
	}
	page := UserPage{Items: items}
	if len(items) > limit {
		page.NextCursor = encodeCursor(listCursor{CreatedAt: items[limit-1].CreatedAt, UserID: items[limit-1].UserID})
		items = items[:limit]
	}
	page.Items = items
	return page, nil
}

func (r *MongoRepository) Update(ctx context.Context, value User, expectedVersion int64) error {
	result, err := r.users.ReplaceOne(ctx, bson.M{"userId": value.UserID, "version": expectedVersion}, value)
	if err != nil {
		return mapMongoError(err, ErrUserAlreadyExists)
	}
	if result.MatchedCount != 1 {
		return ErrVersionConflict
	}
	return nil
}

func (r *MongoRepository) EnsureBuiltinRoles(ctx context.Context) error {
	now := time.Now().UTC()
	for _, role := range BuiltinRoles(now) {
		_, err := r.roles.UpdateOne(ctx, bson.M{"roleId": role.RoleID}, bson.M{"$set": bson.M{"name": role.Name, "description": role.Description, "permissions": role.Permissions, "builtin": true}, "$setOnInsert": bson.M{"roleId": role.RoleID, "version": role.Version, "createdAt": role.CreatedAt, "updatedAt": role.UpdatedAt}}, options.Update().SetUpsert(true))
		if err != nil {
			return err
		}
	}
	return nil
}

func (r *MongoRepository) CreateRole(ctx context.Context, role Role) error {
	err := r.roles.InsertOne(ctx, role)
	return mapMongoError(err, ErrRoleAlreadyExists)
}

func (r *MongoRepository) ListRoles(ctx context.Context) ([]Role, error) {
	items, err := r.roles.Find(ctx, bson.M{}, options.Find().SetSort(bson.D{{Key: "builtin", Value: -1}, {Key: "name", Value: 1}}))
	if err != nil {
		return nil, err
	}
	return items, nil
}

func (r *MongoRepository) GetRoles(ctx context.Context, roleIDs []string) ([]Role, error) {
	if len(roleIDs) == 0 {
		return nil, nil
	}
	items, err := r.roles.Find(ctx, bson.M{"roleId": bson.M{"$in": roleIDs}})
	if err != nil {
		return nil, err
	}
	if len(items) != len(roleIDs) {
		return nil, ErrRoleNotFound
	}
	return items, nil
}

func (r *MongoRepository) CreateFriendship(ctx context.Context, value Friend) error {
	err := r.friends.InsertOne(ctx, value)
	return mapMongoError(err, ErrFriendAlreadyExists)
}

func (r *MongoRepository) ListFriendships(ctx context.Context, userID string, limit int) ([]Friend, error) {
	items, _, err := r.ListFriendshipsPage(ctx, userID, "", limit)
	return items, err
}

func (r *MongoRepository) ListFriendshipsPage(ctx context.Context, userID, next string, limit int) ([]Friend, string, error) {
	participantFilter := bson.M{"$or": bson.A{bson.M{"userA": userID}, bson.M{"userB": userID}}}
	filter := participantFilter
	if next != "" {
		cursor, err := decodeCursor(next)
		if err != nil {
			return nil, "", err
		}
		filter = bson.M{"$and": bson.A{participantFilter, bson.M{"$or": bson.A{bson.M{"createdAt": bson.M{"$lt": cursor.CreatedAt}}, bson.M{"createdAt": cursor.CreatedAt, "friendshipId": bson.M{"$lt": cursor.UserID}}}}}}
	}
	limit = normalizeLimit(limit)
	items, err := r.friends.Find(ctx, filter, options.Find().SetSort(bson.D{{Key: "createdAt", Value: -1}, {Key: "friendshipId", Value: -1}}).SetLimit(int64(limit+1)))
	if err != nil {
		return nil, "", err
	}
	nextCursor := ""
	if len(items) > limit {
		nextCursor = encodeCursor(listCursor{CreatedAt: items[limit-1].CreatedAt, UserID: items[limit-1].FriendshipID})
		items = items[:limit]
	}
	return items, nextCursor, nil
}

func (r *MongoRepository) UpdateFriendRemark(ctx context.Context, userID, friendUserID, remark string) error {
	a, b, _, err := CanonicalFriendUsers(userID, friendUserID)
	if err != nil {
		return err
	}
	field := "remarkA"
	if userID == b {
		field = "remarkB"
	}
	result, err := r.friends.UpdateOne(ctx, bson.M{"userA": a, "userB": b}, bson.M{"$set": bson.M{field: remark, "updatedAt": time.Now().UTC()}})
	if err != nil {
		return err
	}
	if result.MatchedCount == 0 {
		return ErrUserNotFound
	}
	return nil
}

func (r *MongoRepository) Ping(ctx context.Context) error { return r.client.Ping(ctx) }

func (r *MongoRepository) Close(ctx context.Context) error { return r.client.Close(ctx) }

func mapMongoError(err error, duplicate error) error {
	if mongostore.IsDuplicate(err) {
		return duplicate
	}
	return err
}
