package main

import (
	"log/slog"
	"os"
	"time"

	"github.com/robfig/cron/v3"

	iface "example.com/goa-todo/internal/interface/cron"
	"example.com/goa-todo/internal/usecase"
)

func main() {
	logger := slog.Default()
	uc := buildUsecase()

	schedule := getenv("CRON_SCHEDULE", "0 */5 * * * *") // every 5 minutes
	c := cron.New(cron.WithSeconds(), cron.WithLocation(time.UTC))
	_, _ = c.AddJob(schedule, cron.NewTodoCron(uc, logger))
	c.Run()
}

func getenv(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}
