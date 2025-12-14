package scheduler

import (
	"context"
	"sync"
	"time"

	"github.com/kadirdeniz/golang-cron-job/infrastructure"
	"github.com/kadirdeniz/golang-cron-job/internal/message"
	"go.uber.org/zap"
)

type tickerScheduler struct {
	config  infrastructure.Scheduler
	logger  infrastructure.Logger
	useCase message.SendUnsendMessagesUseCase

	mu      sync.Mutex
	running bool

	ctx    context.Context
	cancel context.CancelFunc
}

func NewTickerScheduler(
	config infrastructure.Scheduler,
	logger infrastructure.Logger,
	useCase message.SendUnsendMessagesUseCase,
) Scheduler {
	return &tickerScheduler{
		config:  config,
		useCase: useCase,
		logger:  logger,
	}
}

func (t *tickerScheduler) Start(parentCtx context.Context) {
	t.mu.Lock()
	if t.running {
		t.mu.Unlock()
		return
	}

	t.ctx, t.cancel = context.WithCancel(parentCtx)
	t.running = true
	t.mu.Unlock()

	go func() {
		ticker := time.NewTicker(time.Duration(t.config.Interval) * time.Second)
		defer ticker.Stop()

		t.logger.Info("scheduler started")

		for {
			select {
			case <-ticker.C:
				if err := t.useCase.Execute(t.ctx); err != nil {
					t.logger.Error("failed to execute job", zap.Error(err))
				} else {
					t.logger.Info("job executed successfully")
				}

			case <-t.ctx.Done():
				t.logger.Info("scheduler stopped")
				return
			}
		}
	}()
}

func (t *tickerScheduler) Stop() {
	t.mu.Lock()
	defer t.mu.Unlock()

	if !t.running {
		return
	}

	t.cancel()
	t.running = false
}
