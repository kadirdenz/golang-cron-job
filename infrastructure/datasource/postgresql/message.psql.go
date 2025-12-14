package postgresql

import (
	"context"

	"github.com/kadirdeniz/golang-cron-job/infrastructure"
	"github.com/kadirdeniz/golang-cron-job/infrastructure/datasource"
	"github.com/kadirdeniz/golang-cron-job/internal/message"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type messagePSQL struct {
	logger    infrastructure.Logger
	client    datasource.Database
	converter MessageConverter
}

func NewMessagePSQL(logger infrastructure.Logger, client datasource.Database, converter MessageConverter) message.Database {
	return &messagePSQL{logger: logger, client: client, converter: converter}
}

func (m *messagePSQL) FetchAndLockUnsent(ctx context.Context) ([]message.Message, error) {
	var messages []message.Message

	return messages, m.client.Client().WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.
			Model(&message.Message{}).
			Clauses(clause.Locking{
				Strength: "UPDATE",
				Options:  "SKIP LOCKED",
			}).
			Where("status = ?", message.MessageStatusPending).
			Where("deleted_at IS NULL").
			Order("created_at").
			Limit(2).
			Find(&messages).Error; err != nil {
			return err
		}

		if len(messages) == 0 {
			return nil
		}

		ids := make([]string, 0, len(messages))
		for _, msg := range messages {
			ids = append(ids, msg.ID)
		}

		if err := tx.
			Model(&message.Message{}).
			Where("id IN (?)", ids).
			Update("status", message.MessageStatusProcessing).Error; err != nil {
			return err
		}

		return nil
	})
}

func (m *messagePSQL) UpdateMessage(ctx context.Context, message *message.Message) error {
	return m.client.Client().WithContext(ctx).Model(&messageSchema{}).Where("id = ?", message.ID).Updates(m.converter.ToSchema(message)).Error
}

func (m *messagePSQL) GetSentMessages(ctx context.Context) ([]message.Message, error) {
	var messages []message.Message

	return messages, m.client.Client().WithContext(ctx).Model(&message.Message{}).Where("status = ?", message.MessageStatusSent).Where("deleted_at IS NULL").Order("updated_at DESC").Find(&messages).Error
}
