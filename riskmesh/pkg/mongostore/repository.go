package mongostore

import (
	"context"
	"errors"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// Repository is a thin generic layer over a Mongo collection. Domain
// repositories still own filters, indexes, validation and domain error
// translation; this type only removes repetitive BSON decode plumbing.
type Repository[T any] struct {
	collection *mongo.Collection
}

func (r *Repository[T]) Collection() *mongo.Collection { return r.collection }

func (r *Repository[T]) InsertOne(ctx context.Context, value T, opts ...*options.InsertOneOptions) error {
	_, err := r.collection.InsertOne(ctx, value, opts...)
	return err
}

func (r *Repository[T]) FindOne(ctx context.Context, filter any, opts ...*options.FindOneOptions) (T, error) {
	var value T
	err := r.collection.FindOne(ctx, filter, opts...).Decode(&value)
	return value, err
}

func (r *Repository[T]) Find(ctx context.Context, filter any, opts ...*options.FindOptions) ([]T, error) {
	cursor, err := r.collection.Find(ctx, filter, opts...)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)
	var values []T
	if err := cursor.All(ctx, &values); err != nil {
		return nil, err
	}
	return values, nil
}

func (r *Repository[T]) ReplaceOne(ctx context.Context, filter any, value T, opts ...*options.ReplaceOptions) (*mongo.UpdateResult, error) {
	return r.collection.ReplaceOne(ctx, filter, value, opts...)
}

func (r *Repository[T]) UpdateOne(ctx context.Context, filter any, update any, opts ...*options.UpdateOptions) (*mongo.UpdateResult, error) {
	return r.collection.UpdateOne(ctx, filter, update, opts...)
}

func (r *Repository[T]) FindOneAndUpdate(ctx context.Context, filter any, update any, opts ...*options.FindOneAndUpdateOptions) (T, error) {
	var value T
	err := r.collection.FindOneAndUpdate(ctx, filter, update, opts...).Decode(&value)
	return value, err
}

func (r *Repository[T]) DeleteOne(ctx context.Context, filter any, opts ...*options.DeleteOptions) error {
	_, err := r.collection.DeleteOne(ctx, filter, opts...)
	return err
}

func CreateIndexes(ctx context.Context, collection *mongo.Collection, indexes []mongo.IndexModel) error {
	if len(indexes) == 0 {
		return nil
	}
	_, err := collection.Indexes().CreateMany(ctx, indexes)
	return err
}

func IsNotFound(err error) bool { return errors.Is(err, mongo.ErrNoDocuments) }

func IsDuplicate(err error) bool {
	var writeException mongo.WriteException
	if !asWriteException(err, &writeException) {
		return false
	}
	for _, item := range writeException.WriteErrors {
		if item.Code == 11000 {
			return true
		}
	}
	return false
}

func asWriteException(err error, target *mongo.WriteException) bool {
	if err == nil {
		return false
	}
	return errors.As(err, target)
}
