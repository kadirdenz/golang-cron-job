package message

import (
	"context"
)

type Database interface {
	UpdateMessage(ctx context.Context, message *Message) error
	FetchAndLockUnsent(ctx context.Context) ([]Message, error)
	GetSentMessages(ctx context.Context) ([]Message, error)
}

type Cache interface {
	SetMessage(ctx context.Context, messageID string) error
}

type SendMessageRequest struct {
	To      string `json:"to"`
	Content string `json:"content"`
}

type SendMessageResponse struct {
	MessageID string `json:"messageId"`
	Message   string `json:"message"`
}

type HTTPClient interface {
	SendMessage(ctx context.Context, request SendMessageRequest) (SendMessageResponse, error)
}
