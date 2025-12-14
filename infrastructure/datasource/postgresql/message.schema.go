package postgresql

import "gorm.io/gorm"

type messageSchema struct {
	*gorm.Model
	Content           string
	PhoneNumber       string
	Status            string
	ProviderMessageID string
}

func (messageSchema) TableName() string {
	return "messages"
}
