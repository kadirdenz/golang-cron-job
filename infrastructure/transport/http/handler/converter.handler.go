package handler

import "github.com/kadirdeniz/golang-cron-job/internal/message"

type MessageConverter interface {
	ToResponse(message message.Message) MessageResponse
	ToResponses(messages []message.Message) []MessageResponse
}

type messageConverter struct{}

func NewMessageConverter() MessageConverter {
	return &messageConverter{}
}

func (c *messageConverter) ToResponse(message message.Message) MessageResponse {
	return MessageResponse{
		Content:           message.Content,
		PhoneNumber:       message.PhoneNumber,
		Status:            message.Status,
		ProviderMessageID: message.ProviderMessageID,
	}
}

func (c *messageConverter) ToResponses(messages []message.Message) []MessageResponse {
	responses := make([]MessageResponse, 0, len(messages))
	for _, message := range messages {
		responses = append(responses, c.ToResponse(message))
	}
	return responses
}
