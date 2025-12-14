package handler

type Response struct {
	Message string      `json:"message"`
	Data    interface{} `json:"data"`
}

type MessageResponse struct {
	Content           string `json:"content"`
	PhoneNumber       string `json:"phone_number"`
	Status            string `json:"status"`
	ProviderMessageID string `json:"provider_message_id"`
}
