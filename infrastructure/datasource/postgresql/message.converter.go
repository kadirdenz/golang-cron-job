package postgresql

import (
	"github.com/kadirdeniz/golang-cron-job/internal/message"
)

type MessageConverter interface {
	ToSchema(entity *message.Message) *messageSchema
}

type messageConverter struct{}

func NewMessageConverter() MessageConverter {
	return &messageConverter{}
}

func (m *messageConverter) ToSchema(entity *message.Message) *messageSchema {
	return &messageSchema{
		Content:           entity.Content,
		PhoneNumber:       entity.PhoneNumber,
		Status:            entity.Status,
		ProviderMessageID: entity.ProviderMessageID,
	}
}
