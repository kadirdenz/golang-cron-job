package message

import (
	"context"

	"github.com/kadirdeniz/golang-cron-job/infrastructure"
	"go.uber.org/zap"
)

type SendUnsendMessagesUseCase interface {
	Execute(ctx context.Context) error
}

type sendUnsendMessagesUseCase struct {
	database   Database
	cache      Cache
	httpClient HTTPClient
	logger     infrastructure.Logger
}

func NewSendUnsendMessagesUseCase(database Database, cache Cache, httpClient HTTPClient, logger infrastructure.Logger) SendUnsendMessagesUseCase {
	return &sendUnsendMessagesUseCase{
		database:   database,
		cache:      cache,
		httpClient: httpClient,
		logger:     logger,
	}
}

func (s *sendUnsendMessagesUseCase) Execute(ctx context.Context) error {
	messages, err := s.database.FetchAndLockUnsent(ctx)
	if err != nil {
		return err
	}

	for _, message := range messages {
		response, err := s.httpClient.SendMessage(ctx, SendMessageRequest{
			To:      message.PhoneNumber,
			Content: message.Content,
		})
		if err != nil {
			err = s.database.UpdateMessage(ctx, message.MarkAsFailed())
			if err != nil {
				s.logger.Error("failed to update message as failed", zap.Error(err))
			}
			continue
		}

		err = s.database.UpdateMessage(ctx, message.MarkAsSent().SetMessageID(response.MessageID))
		if err != nil {
			s.logger.Error("failed to update message as sent", zap.Error(err))
		}

		if err := s.cache.SetMessage(ctx, response.MessageID); err != nil {
			s.logger.Error("failed to set message in cache", zap.Error(err))
		}
	}

	return nil
}
