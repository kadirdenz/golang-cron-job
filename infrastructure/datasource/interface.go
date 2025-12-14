package datasource

import (
	"context"

	redisClient "github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

type Datasource interface {
	Connect(ctx context.Context) error
	Disconnect() error
}

type Database interface {
	Datasource
	Client() *gorm.DB
}

type Cache interface {
	Datasource
	Client() *redisClient.Client
}
