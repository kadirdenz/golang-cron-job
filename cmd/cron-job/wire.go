//go:build wireinject
// +build wireinject

package main

import (
	"github.com/google/wire"
	"github.com/kadirdeniz/golang-cron-job/infrastructure"
	httpClient "github.com/kadirdeniz/golang-cron-job/infrastructure/api-call/http"
	"github.com/kadirdeniz/golang-cron-job/infrastructure/datasource"
	"github.com/kadirdeniz/golang-cron-job/infrastructure/datasource/postgresql"
	"github.com/kadirdeniz/golang-cron-job/infrastructure/datasource/redis"
	"github.com/kadirdeniz/golang-cron-job/infrastructure/transport/http"
	"github.com/kadirdeniz/golang-cron-job/infrastructure/transport/http/handler"
	"github.com/kadirdeniz/golang-cron-job/internal/message"
	"github.com/kadirdeniz/golang-cron-job/internal/scheduler"
)

type App struct {
	Logger                    infrastructure.Logger
	Config                    infrastructure.Config
	Database                  datasource.Database
	Cache                     datasource.Cache
	SendUnsendMessagesUseCase message.SendUnsendMessagesUseCase
	Scheduler                 scheduler.Scheduler
	Server                    http.Server
	Router                    http.Router
	HealthHandler             handler.HealthHandler
	SchedularHandler          handler.SchedularHandler
	MessageHandler            handler.MessageHandler
}

func InitializeApp() (*App, error) {
	wire.Build(
		infrastructure.NewLogger,
		infrastructure.NewConfig,
		getDatabaseConfig,
		getCacheConfig,
		getAPIConfig,
		getSchedulerConfig,
		getServerConfig,
		postgresql.NewPostgreSQL,
		postgresql.NewMessageConverter,
		redis.NewRedis,
		adaptDatabaseToMessage,
		adaptCacheToMessage,
		adaptHTTPClientToMessage,
		message.NewSendUnsendMessagesUseCase,
		scheduler.NewTickerScheduler,
		handler.NewHealthHandler,
		handler.NewSchedularHandler,
		handler.NewMessageConverter,
		handler.NewMessageHandler,
		http.NewRouter,
		http.NewServer,
		newApp,
	)
	return nil, nil
}

func getDatabaseConfig(config infrastructure.Config) infrastructure.Database {
	return config.Database
}

func getCacheConfig(config infrastructure.Config) infrastructure.Cache {
	return config.Cache
}

func getAPIConfig(config infrastructure.Config) infrastructure.API {
	return config.API
}

func getSchedulerConfig(config infrastructure.Config) infrastructure.Scheduler {
	return config.Scheduler
}

func getServerConfig(config infrastructure.Config) infrastructure.Server {
	return config.Server
}

func adaptDatabaseToMessage(logger infrastructure.Logger, db datasource.Database, converter postgresql.MessageConverter) message.Database {
	return postgresql.NewMessagePSQL(logger, db, converter)
}

func adaptCacheToMessage(logger infrastructure.Logger, cache datasource.Cache) message.Cache {
	return redis.NewMessageRedis(logger, cache)
}

func adaptHTTPClientToMessage(logger infrastructure.Logger, config infrastructure.API) message.HTTPClient {
	return httpClient.NewHTTPClient(logger, config)
}

func newApp(
	logger infrastructure.Logger,
	config infrastructure.Config,
	database datasource.Database,
	cache datasource.Cache,
	useCase message.SendUnsendMessagesUseCase,
	scheduler scheduler.Scheduler,
	server http.Server,
	router http.Router,
	healthHandler handler.HealthHandler,
	schedularHandler handler.SchedularHandler,
	messageHandler handler.MessageHandler,
) *App {
	return &App{
		Logger:                    logger,
		Config:                    config,
		Database:                  database,
		Cache:                     cache,
		SendUnsendMessagesUseCase: useCase,
		Scheduler:                 scheduler,
		Server:                    server,
		Router:                    router,
		HealthHandler:             healthHandler,
		SchedularHandler:          schedularHandler,
		MessageHandler:            messageHandler,
	}
}
