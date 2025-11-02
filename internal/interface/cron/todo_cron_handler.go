// internal/interface/cron/todo_cron_handler.go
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
	if logger == nil {
		logger = slog.Default()
	}
	return &TodoCron{uc: uc, logger: logger}
}

func (j *TodoCron) Run() {
	// extra safety in case struct was constructed differently
	lg := j.logger
	if lg == nil {
		lg = slog.Default()
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	title := "auto: " + time.Now().Format("2006-01-02 15:04:05")
	if _, err := j.uc.Create(ctx, title); err != nil {
		lg.Error("failed to create todo from cron", "err", err)
		return
	}
	lg.Info("created todo from cron", "title", title)
}
