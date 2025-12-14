package http

import (
	"context"

	"github.com/gofiber/fiber/v2"
	"github.com/kadirdeniz/golang-cron-job/infrastructure"
)

type Server interface {
	Start(ctx context.Context) error
	Stop(ctx context.Context) error
}

type server struct {
	app    *fiber.App
	router Router
	config infrastructure.Server
}

func NewServer(router Router, config infrastructure.Server) Server {
	return &server{
		router: router,
		config: config,
	}
}

func (s *server) Start(ctx context.Context) error {
	s.app = fiber.New()
	s.router.Setup(s.app)
	return s.app.Listen(":" + s.config.Port)
}

func (s *server) Stop(ctx context.Context) error {
	return s.app.ShutdownWithContext(ctx)
}
