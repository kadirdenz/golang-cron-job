package http

import (
	"os"
	"path/filepath"

	"github.com/gofiber/contrib/swagger"
	"github.com/gofiber/fiber/v2"
	"github.com/kadirdeniz/golang-cron-job/infrastructure/transport/http/handler"
)

type Router interface {
	Setup(app *fiber.App)
}

type router struct {
	healthHandler    handler.HealthHandler
	schedularHandler handler.SchedularHandler
	messageHandler   handler.MessageHandler
}

func NewRouter(healthHandler handler.HealthHandler, schedularHandler handler.SchedularHandler, messageHandler handler.MessageHandler) Router {
	return &router{
		healthHandler:    healthHandler,
		schedularHandler: schedularHandler,
		messageHandler:   messageHandler,
	}
}

func (r *router) Setup(app *fiber.App) {
	app.Use(swagger.New(swagger.Config{
		Path:     "/docs",
		Title:    "Cron Job API",
		FilePath: getSwaggerPath(),
	}))

	app.Get("/docs", func(c *fiber.Ctx) error {
		return c.Redirect("/docs/index.html")
	})

	app.Get("/health", r.healthHandler.Handle)

	api := app.Group("/api")
	scheduler := api.Group("/scheduler")

	scheduler.Post("/start", r.schedularHandler.Start)
	scheduler.Post("/stop", r.schedularHandler.Stop)

	message := api.Group("/messages")
	message.Get("/sent", r.messageHandler.GetSentMessages)
}

func GetProjectRoot() string {
	dir, err := os.Getwd()
	if err != nil {
		return ""
	}

	for {
		if _, err := os.Stat(filepath.Join(dir, "Makefile")); err == nil {
			return dir
		}

		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}

	execPath, err := os.Executable()
	if err != nil {
		return ""
	}

	return filepath.Dir(execPath)
}

func getSwaggerPath() string {
	return filepath.Join(GetProjectRoot(), "infrastructure", "transport", "http", "handler", "docs", "swagger.json")
}
