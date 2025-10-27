package cron

import (
	"log"
	"time"

	"example.com/goa-todo/internal/usecase"
)

type TodoCronHandler struct {
	uc *usecase.TodoUsecase
}

func NewTodoCronHandler(uc *usecase.TodoUsecase) *TodoCronHandler {
	return &TodoCronHandler{uc: uc}
}

// Run executes a scheduled Create() usecase
func (h *TodoCronHandler) Run() {

	title := "Scheduled task at " + time.Now().Format("2006-01-02 15:04:05")
	id, err := h.uc.Create(title)
	if err != nil {
		log.Printf("❌ [CRON] Failed to create Todo: %v", err)
		return
	}

	log.Printf("✅ [CRON] Created Todo with ID: %s", id)
}
