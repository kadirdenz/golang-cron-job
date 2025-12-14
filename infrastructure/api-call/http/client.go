package http

import (
	"context"
	"fmt"
	"time"

	"github.com/go-resty/resty/v2"
	"github.com/kadirdeniz/golang-cron-job/infrastructure"
	"github.com/kadirdeniz/golang-cron-job/internal/message"
	"go.uber.org/zap"
)

type httpClient struct {
	logger infrastructure.Logger
	client *resty.Client
	config infrastructure.API
}

func NewHTTPClient(logger infrastructure.Logger, config infrastructure.API) message.HTTPClient {
	client := resty.New().
		SetHeader("Content-Type", "application/json").
		SetHeader("x-ins-auth-key", config.APIKey).
		SetBaseURL(config.BASE_URL).
		SetRetryCount(config.RetryCount).
		SetRetryWaitTime(time.Duration(config.RetryWaitTime) * time.Second).
		SetRetryMaxWaitTime(time.Duration(config.RetryMaxWaitTime) * time.Second).
		SetTimeout(time.Duration(config.Timeout) * time.Second).
		SetDebug(config.Debug)

	return &httpClient{
		logger: logger,
		client: client,
	}
}

func (h *httpClient) SendMessage(ctx context.Context, request message.SendMessageRequest) (message.SendMessageResponse, error) {
	var response message.SendMessageResponse

	resp, err := h.client.R().
		SetContext(ctx).
		SetBody(request).
		SetResult(&response).
		Post(h.config.BASE_URL)

	if err != nil {
		h.logger.Error("failed to send message", zap.Error(err))
		return message.SendMessageResponse{}, err
	}

	if resp.IsError() {
		h.logger.Error("provider returned error",
			zap.Int("status", resp.StatusCode()),
			zap.String("body", string(resp.Body())),
		)
		return message.SendMessageResponse{}, fmt.Errorf("provider error")
	}

	return response, nil
}
