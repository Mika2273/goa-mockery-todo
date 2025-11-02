package main

import (
	"context"
	"example.com/goa-todo/internal/appcontext"
	iface "example.com/goa-todo/internal/interface/http"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	todohttp "example.com/goa-todo/gen/http/todos/server"
	todogen "example.com/goa-todo/gen/todos"

	goahttp "goa.design/goa/v3/http"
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

	// ---- 3. Create handler ----
	handler := iface.NewTodoService(uc)

	// ---- 4. Create handler ----
	endpoints := todogen.NewEndpoints(handler)
	mux := goahttp.NewMuxer()
	server := todohttp.New(
		endpoints,
		mux,
		goahttp.RequestDecoder,
		goahttp.ResponseEncoder,
		nil,
		nil,
	)

	todohttp.Mount(mux, server)

	addr := "localhost:8282"
	srv := &http.Server{
		Addr:    addr,
		Handler: mux,
	}
	log.Printf("listening on http://%s", addr)
	// start server in a goroutine so we can listen for signals
	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal(err)
		}
	}()

	// wait for Ctrl+C / SIGTERM (your ctx is already wired to those signals)
	<-ctx.Done()
	log.Println("shutting down...")

	// give in-flight requests up to 5s to finish
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		// fallback: force close if needed
		_ = srv.Close()
		log.Printf("forced close due to: %v", err)
	}

	log.Println("server stopped cleanly")
}
