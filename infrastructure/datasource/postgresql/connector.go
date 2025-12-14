package postgresql

import (
	"context"
	"fmt"

	"github.com/kadirdeniz/golang-cron-job/infrastructure"
	"github.com/kadirdeniz/golang-cron-job/infrastructure/datasource"
	"go.uber.org/zap"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type postgresql struct {
	logger infrastructure.Logger
	client *gorm.DB
	config infrastructure.Database
}

func NewPostgreSQL(config infrastructure.Database, logger infrastructure.Logger) datasource.Database {
	return &postgresql{
		client: nil,
		config: config,
		logger: logger,
	}
}

func (p *postgresql) Connect(ctx context.Context) error {
	client, err := gorm.Open(postgres.Open(p.ConnectionURL()), &gorm.Config{})
	if err != nil {
		p.logger.Error("failed to connect to database", zap.String("url", p.ConnectionURL()), zap.Error(err), zap.Error(err))
		return err
	}

	db, err := client.DB()
	if err != nil {
		p.logger.Error("failed to get database", zap.String("url", p.ConnectionURL()), zap.Error(err))
		return err
	}

	if err := db.PingContext(ctx); err != nil {
		p.logger.Error("failed to ping database", zap.String("url", p.ConnectionURL()), zap.Error(err))
		return err
	}

	p.client = client

	p.logger.Info("connected to database")

	return nil
}

func (p *postgresql) Disconnect() error {
	if p.client != nil {
		db, err := p.client.DB()
		if err != nil {
			p.logger.Error("failed to disconnect from database", zap.Error(err))
			return err
		}

		p.logger.Info("disconnected from database")

		return db.Close()
	}

	return nil
}

func (p *postgresql) Client() *gorm.DB {
	return p.client
}

func (p *postgresql) ConnectionURL() string {
	return fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=%s", p.config.User, p.config.Password, p.config.Host, p.config.Port, p.config.DB, p.config.SSLMode)
}
