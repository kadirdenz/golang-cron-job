package handler

import (
	"github.com/gofiber/fiber/v2"
	"github.com/kadirdeniz/golang-cron-job/infrastructure"
	"github.com/kadirdeniz/golang-cron-job/internal/message"
)

type MessageHandler interface {
	GetSentMessages(ctx *fiber.Ctx) error
}

type messageHandler struct {
	logger           infrastructure.Logger
	messageDatabase  message.Database
	messageConverter MessageConverter
}

func NewMessageHandler(logger infrastructure.Logger, messageDatabase message.Database, messageConverter MessageConverter) MessageHandler {
	return &messageHandler{logger: logger, messageDatabase: messageDatabase, messageConverter: messageConverter}
}

// @Summary     Get Sent Messages
// @Description Get all sent messages
// @Tags        Message
// @Accept      json
// @Produce     json
// @Router      /api/messages/sent [get]
// @Success     200 {object} handler.Response "Sent messages"
// @Failure     500 {object} handler.Response "Failed to get sent messages"
func (h *messageHandler) GetSentMessages(ctx *fiber.Ctx) error {
	messages, err := h.messageDatabase.GetSentMessages(ctx.Context())
	if err != nil {
		return ctx.Status(fiber.StatusInternalServerError).JSON(Response{
			Message: "Failed to get sent messages",
		})
	}

	return ctx.JSON(Response{
		Message: "Sent messages",
		Data:    h.messageConverter.ToResponses(messages),
	})
}
