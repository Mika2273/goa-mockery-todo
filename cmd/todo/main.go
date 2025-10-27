package main

import (
	iface "example.com/goa-todo/internal/interface/http"
	"log"
	"net/http"

	todohttp "example.com/goa-todo/gen/http/todos/server"
	todogen "example.com/goa-todo/gen/todos"

	"example.com/goa-todo/internal/infrastructure/memory"
	"example.com/goa-todo/internal/usecase"
	goahttp "goa.design/goa/v3/http"
)

func main() {
	// DI: repo -> usecase -> service(goa)
	repo := memory.NewInMemoryTodoRepo()
	uc := usecase.NewTodoUsecase(repo)
	svc := iface.NewTodoService(uc)

	// Setup goa http server
	endpoints := todogen.NewEndpoints(svc)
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
