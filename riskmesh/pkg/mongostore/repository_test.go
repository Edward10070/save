package mongostore

import (
	"errors"
	"testing"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type repositoryTestDocument struct {
	ID string `bson:"id"`
}

func TestMongoConfigDefaultsAndTypedCollection(t *testing.T) {
	value := (Config{}).withDefaults()
	if value.ServerSelectionTimeout <= 0 || value.ConnectTimeout <= 0 || value.MaxPoolSize != 200 || value.MinPoolSize != 10 {
		t.Fatalf("unexpected defaults: %+v", value)
	}
	client, err := mongo.NewClient(options.Client().ApplyURI("mongodb://127.0.0.1:27017"))
	if err != nil {
		t.Fatalf("new mongo client: %v", err)
	}
	wrapper := &Client{raw: client, db: client.Database("unit")}
	repository := Collection[repositoryTestDocument](wrapper, "documents")
	if repository.Collection().Name() != "documents" || repository.Collection().Database().Name() != "unit" {
		t.Fatalf("unexpected typed collection: %s/%s", repository.Collection().Database().Name(), repository.Collection().Name())
	}
}

func TestMongoErrorClassification(t *testing.T) {
	if !IsNotFound(mongo.ErrNoDocuments) || !IsNotFound(errors.Join(errors.New("wrapped"), mongo.ErrNoDocuments)) {
		t.Fatal("not-found classification failed")
	}
	duplicate := mongo.WriteException{WriteErrors: []mongo.WriteError{{Code: 11000}}}
	if !IsDuplicate(duplicate) {
		t.Fatal("duplicate classification failed")
	}
	if IsDuplicate(errors.New("duplicate")) || IsDuplicate(nil) {
		t.Fatal("non-Mongo duplicate was classified as duplicate")
	}
	if err := CreateIndexes(nil, nil, nil); err != nil {
		t.Fatalf("empty index list: %v", err)
	}
}
