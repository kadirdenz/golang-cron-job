package message

import (
	"context"
)

type GetSentMessagesUseCase interface {
	Execute(ctx context.Context) ([]Message, error)
}

type getSentMessagesUseCase struct {
	database Database
}

func NewGetSentMessagesUseCase(database Database) GetSentMessagesUseCase {
	return &getSentMessagesUseCase{database: database}
}

func (u *getSentMessagesUseCase) Execute(ctx context.Context) ([]Message, error) {
	return u.database.GetSentMessages(ctx)
}
