package store

import (
	"context"
	"time"

	"github.com/riskmesh/riskmesh/internal/domain"
	"github.com/riskmesh/riskmesh/pkg/mongostore"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type MongoIncidentRepository struct {
	client    *mongostore.Client
	incidents *mongostore.Repository[domain.Incident]
	events    *mongostore.Repository[domain.IncidentEvent]
}

func NewMongoIncidentRepository(ctx context.Context, uri, database string) (*MongoIncidentRepository, error) {
	client, err := mongostore.New(ctx, mongostore.Config{URI: uri, Database: database, ServerSelectionTimeout: 5 * time.Second, ConnectTimeout: 5 * time.Second, MaxPoolSize: 200, MinPoolSize: 10, RetryWrites: true})
	if err != nil {
		return nil, err
	}
	repo := &MongoIncidentRepository{client: client, incidents: mongostore.Collection[domain.Incident](client, "incidents"), events: mongostore.Collection[domain.IncidentEvent](client, "incident_events")}
	if err := repo.ensureIndexes(ctx); err != nil {
		_ = client.Close(ctx)
		return nil, err
	}
	return repo, nil
}

func (r *MongoIncidentRepository) ensureIndexes(ctx context.Context) error {
	err := mongostore.CreateIndexes(ctx, r.incidents.Collection(), []mongo.IndexModel{
		{Keys: bson.D{{Key: "incidentId", Value: 1}}, Options: options.Index().SetUnique(true)},
		{Keys: bson.D{{Key: "status", Value: 1}, {Key: "updatedAt", Value: -1}}},
		{Keys: bson.D{{Key: "status", Value: 1}, {Key: "severity", Value: 1}, {Key: "updatedAt", Value: -1}}},
		{Keys: bson.D{{Key: "correlationFingerprint", Value: 1}, {Key: "status", Value: 1}, {Key: "updatedAt", Value: -1}}},
		{Keys: bson.D{{Key: "idempotencyKey", Value: 1}}, Options: options.Index().SetUnique(true).SetSparse(true)},
	})
	if err != nil {
		return err
	}
	return mongostore.CreateIndexes(ctx, r.events.Collection(), []mongo.IndexModel{{Keys: bson.D{{Key: "incidentId", Value: 1}, {Key: "sequence", Value: 1}}, Options: options.Index().SetUnique(true)}})
}

func (r *MongoIncidentRepository) Create(ctx context.Context, incident domain.Incident) error {
	err := r.incidents.InsertOne(ctx, incident)
	return err
}

func (r *MongoIncidentRepository) Get(ctx context.Context, incidentID string) (domain.Incident, error) {
	incident, err := r.incidents.FindOne(ctx, bson.M{"incidentId": incidentID})
	if mongostore.IsNotFound(err) {
		return domain.Incident{}, domain.ErrIncidentNotFound
	}
	return incident, err
}

func (r *MongoIncidentRepository) List(ctx context.Context, status domain.IncidentStatus) ([]domain.Incident, error) {
	filter := bson.M{}
	if status != "" {
		filter["status"] = status
	}
	items, err := r.incidents.Find(ctx, filter, options.Find().SetSort(bson.D{{Key: "updatedAt", Value: -1}}))
	if err != nil {
		return nil, err
	}
	return items, nil
}

func (r *MongoIncidentRepository) Update(ctx context.Context, incident domain.Incident, event domain.IncidentEvent) error {
	return r.client.WithTransaction(ctx, func(sc mongo.SessionContext) error {
		result, err := r.incidents.ReplaceOne(sc, bson.M{"incidentId": incident.IncidentID, "version": incident.Version - 1}, incident)
		if err != nil {
			return err
		}
		if result.MatchedCount != 1 {
			return domain.ErrInvalidTransition
		}
		if event.Type != "" {
			if err := r.events.InsertOne(sc, event); err != nil {
				return err
			}
		}
		return nil
	})
}

func (r *MongoIncidentRepository) Ping(ctx context.Context) error {
	return r.client.Ping(ctx)
}

func (r *MongoIncidentRepository) Close(ctx context.Context) error {
	return r.client.Close(ctx)
}
