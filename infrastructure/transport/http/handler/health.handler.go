package handler

import (
	"github.com/gofiber/fiber/v2"
	"github.com/kadirdeniz/golang-cron-job/infrastructure"
)

type HealthHandler interface {
	Handle(ctx *fiber.Ctx) error
}

type healthHandler struct {
	logger infrastructure.Logger
}

func NewHealthHandler(logger infrastructure.Logger) HealthHandler {
	return &healthHandler{logger: logger}
}

// @Summary     Health Check
// @Description Check if the server is running
// @Tags        Health
// @Accept      json
// @Produce     json
// @Router      /health [get]
// @Success     200 {object} handler.Response "Health check successful"
func (h *healthHandler) Handle(ctx *fiber.Ctx) error {
	return ctx.JSON(Response{
		Message: "Health check successful",
	})
}
