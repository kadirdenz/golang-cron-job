package redis

import (
	"context"
	"fmt"

	"github.com/kadirdeniz/golang-cron-job/infrastructure"
	"github.com/kadirdeniz/golang-cron-job/infrastructure/datasource"
	redisClient "github.com/redis/go-redis/v9"
	"go.uber.org/zap"
)

type redis struct {
	logger infrastructure.Logger
	client *redisClient.Client
	config infrastructure.Cache
}

func NewRedis(config infrastructure.Cache, logger infrastructure.Logger) datasource.Cache {
	return &redis{
		client: nil,
		config: config,
		logger: logger,
	}
}

func (r *redis) Connect(ctx context.Context) error {
	client := redisClient.NewClient(&redisClient.Options{
		Addr:     r.ConnectionURL(),
		Password: r.config.Password,
		DB:       r.config.DB,
	})

	if _, err := client.Ping(ctx).Result(); err != nil {
		r.logger.Error("failed to ping redis", zap.String("url", r.ConnectionURL()), zap.Error(err))
		return err
	}

	r.client = client

	r.logger.Info("connected to redis")

	return nil
}

func (r *redis) Disconnect() error {
	if r.client != nil {
		if err := r.client.Close(); err != nil {
			r.logger.Error("failed to disconnect from redis", zap.Error(err))
			return err
		}

		r.logger.Info("disconnected from redis")
	}

	return nil
}

func (r *redis) Client() *redisClient.Client {
	return r.client
}

func (r *redis) ConnectionURL() string {
	return fmt.Sprintf("%s:%s", r.config.Host, r.config.Port)
}
