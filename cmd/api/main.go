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
	log.Printf("listening on http://%s", addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatal(err)
	}
}
