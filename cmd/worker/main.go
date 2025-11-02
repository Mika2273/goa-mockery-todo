package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/robfig/cron/v3"

	"example.com/goa-todo/internal/appcontext"
	cronif "example.com/goa-todo/internal/interface/cron"
)

func main() {
	// ---- 1. Root context with signal cancel ----
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// ---- 2. Build usecase ----
	uc, cleanup, err := appcontext.BuildUsecase(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer cleanup()

	// ---- 3. Initialize cron scheduler ----
	c := cron.New(
		cron.WithSeconds(),            // allow seconds field in the schedule
		cron.WithLocation(time.Local), // or time.UTC if you prefer UTC
	)

	// ---- 4. Register cron job ----
	schedule := os.Getenv("CRON_SCHEDULE")
	if schedule == "" {
		schedule = "0 */5 * * * *" // default: every 5 minutes
	}
	_, err = c.AddJob(schedule, cronif.NewTodoCron(uc, nil))
	if err != nil {
		log.Fatalf("❌ Failed to add cron job: %v", err)
	}

	log.Printf("✅ Cron worker started (schedule: %s)", schedule)

	// ---- 5. Start sch eduler ----
	c.Start()
	defer func() {
		log.Println("🛑 Stopping cron scheduler...")
		c.Stop()
	}()

	// ---- 6. Wait for exit signal ----
	<-ctx.Done()
	log.Println("📴 Received stop signal, shutting down gracefully...")
}
