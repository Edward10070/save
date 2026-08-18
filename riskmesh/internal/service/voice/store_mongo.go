package voice

import (
	"context"
	"time"

	"github.com/riskmesh/riskmesh/pkg/mongostore"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// MongoRepository is the durable repository used by clustered orchestrator
// instances. The repository is intentionally injected behind Repository so a
// process can still run with the memory implementation in local tests.
type MongoRepository struct {
	client *mongostore.Client
	calls  *mongostore.Repository[Call]
}

func NewMongoRepository(ctx context.Context, uri, database string) (*MongoRepository, error) {
	client, err := mongostore.New(ctx, mongostore.Config{
		URI:                    uri,
		Database:               database,
		ServerSelectionTimeout: 5 * time.Second,
		ConnectTimeout:         5 * time.Second,
		MaxPoolSize:            200,
		MinPoolSize:            10,
		RetryWrites:            true,
	})
	if err != nil {
		return nil, err
	}
	repository := &MongoRepository{client: client, calls: mongostore.Collection[Call](client, "outbound_calls")}
	if err := repository.ensureIndexes(ctx); err != nil {
		_ = client.Close(ctx)
		return nil, err
	}
	return repository, nil
}

func (r *MongoRepository) ensureIndexes(ctx context.Context) error {
	return mongostore.CreateIndexes(ctx, r.calls.Collection(), []mongo.IndexModel{
		{Keys: bson.D{{Key: "callId", Value: 1}}, Options: options.Index().SetUnique(true)},
		{Keys: bson.D{{Key: "userId", Value: 1}, {Key: "createdAt", Value: -1}}},
		{Keys: bson.D{{Key: "status", Value: 1}, {Key: "updatedAt", Value: -1}}},
	})
}

func (r *MongoRepository) Create(ctx context.Context, value Call) error {
	if err := r.calls.InsertOne(ctx, value); mongostore.IsDuplicate(err) {
		return ErrCallDuplicate
	} else {
		return err
	}
}

func (r *MongoRepository) Get(ctx context.Context, callID string) (Call, error) {
	value, err := r.calls.FindOne(ctx, bson.M{"callId": callID})
	if mongostore.IsNotFound(err) {
		return Call{}, ErrCallNotFound
	}
	return value, err
}

func (r *MongoRepository) Update(ctx context.Context, value Call) error {
	result, err := r.calls.ReplaceOne(ctx, bson.M{"callId": value.CallID}, value)
	if err != nil {
		return err
	}
	if result.MatchedCount != 1 {
		return ErrCallNotFound
	}
	return nil
}

func (r *MongoRepository) Ping(ctx context.Context) error  { return r.client.Ping(ctx) }
func (r *MongoRepository) Close(ctx context.Context) error { return r.client.Close(ctx) }
