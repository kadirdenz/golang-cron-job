package redis

import (
	"context"
	"encoding/json"
	"time"

	"github.com/kadirdeniz/golang-cron-job/infrastructure"
	"github.com/kadirdeniz/golang-cron-job/infrastructure/datasource"
	"github.com/kadirdeniz/golang-cron-job/internal/message"
	"go.uber.org/zap"
)

type messageRedis struct {
	logger infrastructure.Logger
	client datasource.Cache
}

func NewMessageRedis(logger infrastructure.Logger, client datasource.Cache) message.Cache {
	return &messageRedis{logger: logger, client: client}
}

type SentMessageCache struct {
	MessageID string    `json:"message_id"`
	SentAt    time.Time `json:"sent_at"`
}

func (m *messageRedis) SetMessage(ctx context.Context, messageID string) error {
	payload := SentMessageCache{
		MessageID: messageID,
		SentAt:    time.Now().UTC(),
	}

	bytes, err := json.Marshal(payload)
	if err != nil {
		m.logger.Error("failed to marshal message", zap.Error(err))
		return err
	}

	key := "sent_message:" + messageID
	return m.client.Client().Set(ctx, key, bytes, 0).Err()
}
