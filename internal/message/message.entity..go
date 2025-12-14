package message

import (
	"time"
)

const (
	MessageStatusPending    = "pending"
	MessageStatusProcessing = "processing"
	MessageStatusSent       = "sent"
	MessageStatusFailed     = "failed"
)

type Message struct {
	ID                string
	Content           string
	PhoneNumber       string
	Status            string
	ProviderMessageID string
	CreatedAt         time.Time
	UpdatedAt         time.Time
	DeletedAt         *time.Time
}

func (m *Message) MarkAsSent() *Message {
	m.Status = MessageStatusSent
	m.UpdatedAt = time.Now()
	return m
}

func (m *Message) SetMessageID(messageID string) *Message {
	m.ProviderMessageID = messageID
	return m
}

func (m *Message) MarkAsFailed() *Message {
	m.Status = MessageStatusFailed
	m.UpdatedAt = time.Now()
	return m
}
