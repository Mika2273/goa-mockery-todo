package cron

import (
	"context"
	"log/slog"
	"time"

	"example.com/goa-todo/internal/usecase"
)

type TodoCron struct {
	uc     *usecase.TodoUsecase
	logger *slog.Logger
}

func NewTodoCron(uc *usecase.TodoUsecase, logger *slog.Logger) *TodoCron {
	return &TodoCron{uc: uc, logger: logger}
}

// Run is called by the scheduler.
func (j *TodoCron) Run() {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	title := "auto: " + time.Now().Format(time.RFC3339)
	if _, err := j.uc.Create(ctx, title); err != nil {
		j.logger.Error("cron create api failed", "err", err)
		return
	}
	j.logger.Info("cron created api", "title", title)
}
