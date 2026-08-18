package mongostore

import (
	"context"
	"testing"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo/integration/mtest"
)

func TestGenericRepositoryCRUDWithMockMongo(t *testing.T) {
	mt := mtest.New(t, mtest.NewOptions().ClientType(mtest.Mock))
	mt.Run("insert and find one", func(mt *mtest.T) {
		repository := &Repository[repositoryTestDocument]{collection: mt.Coll}
		mt.AddMockResponses(mtest.CreateSuccessResponse())
		if err := repository.InsertOne(context.Background(), repositoryTestDocument{ID: "one"}); err != nil {
			mt.Fatalf("insert: %v", err)
		}
		mt.AddMockResponses(mtest.CreateCursorResponse(0, mt.Coll.Database().Name()+"."+mt.Coll.Name(), mtest.FirstBatch, bson.D{{Key: "id", Value: "one"}}))
		value, err := repository.FindOne(context.Background(), bson.D{{Key: "id", Value: "one"}})
		if err != nil || value.ID != "one" {
			mt.Fatalf("find one value=%+v err=%v", value, err)
		}
	})
	mt.Run("find and mutations", func(mt *mtest.T) {
		repository := &Repository[repositoryTestDocument]{collection: mt.Coll}
		ns := mt.Coll.Database().Name() + "." + mt.Coll.Name()
		mt.AddMockResponses(mtest.CreateCursorResponse(0, ns, mtest.FirstBatch, bson.D{{Key: "id", Value: "one"}}, bson.D{{Key: "id", Value: "two"}}))
		values, err := repository.Find(context.Background(), bson.D{})
		if err != nil || len(values) != 2 || values[1].ID != "two" {
			mt.Fatalf("find values=%+v err=%v", values, err)
		}
		mt.AddMockResponses(mtest.CreateSuccessResponse(bson.E{Key: "n", Value: 1}, bson.E{Key: "nModified", Value: 1}))
		if _, err := repository.ReplaceOne(context.Background(), bson.D{{Key: "id", Value: "one"}}, repositoryTestDocument{ID: "updated"}); err != nil {
			mt.Fatalf("replace: %v", err)
		}
		mt.AddMockResponses(mtest.CreateSuccessResponse(bson.E{Key: "n", Value: 1}, bson.E{Key: "nModified", Value: 1}))
		if _, err := repository.UpdateOne(context.Background(), bson.D{{Key: "id", Value: "one"}}, bson.D{{Key: "$set", Value: bson.D{{Key: "id", Value: "updated"}}}}); err != nil {
			mt.Fatalf("update: %v", err)
		}
		mt.AddMockResponses(mtest.CreateSuccessResponse(bson.E{Key: "value", Value: bson.D{{Key: "id", Value: "updated"}}}))
		value, err := repository.FindOneAndUpdate(context.Background(), bson.D{{Key: "id", Value: "one"}}, bson.D{{Key: "$set", Value: bson.D{{Key: "id", Value: "updated"}}}})
		if err != nil || value.ID != "updated" {
			mt.Fatalf("find and update value=%+v err=%v", value, err)
		}
		mt.AddMockResponses(mtest.CreateSuccessResponse(bson.E{Key: "n", Value: 1}))
		if err := repository.DeleteOne(context.Background(), bson.D{{Key: "id", Value: "updated"}}); err != nil {
			mt.Fatalf("delete: %v", err)
		}
	})
}
