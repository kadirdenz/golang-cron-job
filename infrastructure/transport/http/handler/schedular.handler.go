package handler

import (
	"github.com/gofiber/fiber/v2"
	"github.com/kadirdeniz/golang-cron-job/infrastructure"
	"github.com/kadirdeniz/golang-cron-job/internal/scheduler"
)

type SchedularHandler interface {
	Start(ctx *fiber.Ctx) error
	Stop(ctx *fiber.Ctx) error
}

type schedularHandler struct {
	logger    infrastructure.Logger
	scheduler scheduler.Scheduler
}

func NewSchedularHandler(logger infrastructure.Logger, scheduler scheduler.Scheduler) SchedularHandler {
	return &schedularHandler{logger: logger, scheduler: scheduler}
}

// @Summary     Start Scheduler
// @Description Start the scheduler
// @Tags        Scheduler
// @Accept      json
// @Produce     json
// @Router      /api/scheduler/start [post]
// @Success     200 {object} handler.Response "Scheduler started"
func (h *schedularHandler) Start(ctx *fiber.Ctx) error {
	h.scheduler.Start(ctx.Context())
	return ctx.JSON(Response{
		Message: "Scheduler started",
	})
}

// @Summary     Stop Scheduler
// @Description Stop the scheduler
// @Tags        Scheduler
// @Accept      json
// @Produce     json
// @Router      /api/scheduler/stop [post]
// @Success     200 {object} handler.Response "Scheduler stopped"
func (h *schedularHandler) Stop(ctx *fiber.Ctx) error {
	h.scheduler.Stop()
	return ctx.JSON(Response{
		Message: "Scheduler stopped",
	})
}
