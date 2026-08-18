package mongostore

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"go.mongodb.org/mongo-driver/mongo/readconcern"
	"go.mongodb.org/mongo-driver/mongo/writeconcern"
)

// Config contains process-wide MongoDB client settings. A service should own
// one Client and derive typed repositories from it instead of opening a client
// per collection.
type Config struct {
	URI                    string
	Database               string
	ServerSelectionTimeout time.Duration
	ConnectTimeout         time.Duration
	MaxPoolSize            uint64
	MinPoolSize            uint64
	RetryWrites            bool
}

func (c Config) withDefaults() Config {
	if c.ServerSelectionTimeout <= 0 {
		c.ServerSelectionTimeout = 5 * time.Second
	}
	if c.ConnectTimeout <= 0 {
		c.ConnectTimeout = 5 * time.Second
	}
	if c.MaxPoolSize == 0 {
		c.MaxPoolSize = 200
	}
	if c.MinPoolSize == 0 {
		c.MinPoolSize = 10
	}
	return c
}

type Client struct {
	raw *mongo.Client
	db  *mongo.Database
}

func New(ctx context.Context, config Config) (*Client, error) {
	config = config.withDefaults()
	client, err := mongo.Connect(ctx, options.Client().ApplyURI(config.URI).
		SetServerSelectionTimeout(config.ServerSelectionTimeout).
		SetConnectTimeout(config.ConnectTimeout).
		SetMaxPoolSize(config.MaxPoolSize).
		SetMinPoolSize(config.MinPoolSize).
		SetRetryWrites(config.RetryWrites).
		SetWriteConcern(writeconcern.New(writeconcern.WMajority())))
	if err != nil {
		return nil, err
	}
	pingCtx, cancel := context.WithTimeout(ctx, config.ServerSelectionTimeout)
	defer cancel()
	if err := client.Ping(pingCtx, nil); err != nil {
		_ = client.Disconnect(ctx)
		return nil, err
	}
	return &Client{raw: client, db: client.Database(config.Database)}, nil
}

func Collection[T any](c *Client, name string) *Repository[T] {
	return &Repository[T]{collection: c.db.Collection(name)}
}

func (c *Client) Database() *mongo.Database { return c.db }
func (c *Client) Raw() *mongo.Client        { return c.raw }

func (c *Client) Ping(ctx context.Context) error { return c.raw.Ping(ctx, nil) }

func (c *Client) Close(ctx context.Context) error { return c.raw.Disconnect(ctx) }

// WithTransaction keeps session lifecycle and transaction options in one
// place while allowing repositories to compose multiple typed writes.
func (c *Client) WithTransaction(ctx context.Context, fn func(mongo.SessionContext) error) error {
	session, err := c.raw.StartSession()
	if err != nil {
		return err
	}
	defer session.EndSession(ctx)
	transactionOptions := options.Transaction().
		SetReadConcern(readconcern.Snapshot()).
		SetWriteConcern(writeconcern.New(writeconcern.WMajority()))
	_, err = session.WithTransaction(ctx, func(sc mongo.SessionContext) (any, error) {
		return nil, fn(sc)
	}, transactionOptions)
	return err
}
