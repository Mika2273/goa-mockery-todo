package main

import (
	"context"
	"example.com/goa-todo/internal/infrastructure/db/postgres"
	iface "example.com/goa-todo/internal/interface/http"
	"github.com/jackc/pgx/v5/pgxpool"
	"log"
	"net/http"
	"os"

	todohttp "example.com/goa-todo/gen/http/todos/server"
	todogen "example.com/goa-todo/gen/todos"

	"example.com/goa-todo/internal/usecase"
	goahttp "goa.design/goa/v3/http"
)

func main() {

	// ---- 1. Create a base context for the entire application ----
	ctx := context.Background()

	// ---- 2. Connect to database ----
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		log.Fatal("❌ DATABASE_URL is not set")
	}

	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		log.Fatalf("❌ Failed to parse DSN: %v", err)
	}
	// Verify the actual connection here
	if err := pool.Ping(ctx); err != nil {
		log.Fatalf("❌ Failed to connect to Postgres: %v", err)
	}

	var host, port, db, usr, schema string
	_ = pool.QueryRow(ctx, `select inet_server_addr()::text, inet_server_port()::text, current_database(), current_user, current_schema()`).Scan(&host, &port, &db, &usr, &schema)
	log.Printf("🔎 Connected to %s:%s db=%s user=%s schema=%s", host, port, db, usr, schema)

	defer pool.Close()
	log.Println("✅ Connected to Postgres")

	// ---- 3. Create repository ----
	repo := postgresrepo.NewPostgresTodoRepository(pool)

	// ---- 4. Create usecase ----
	uc := usecase.NewTodoUsecase(repo)

	// ---- 5. Create handler ----
	handler := iface.NewTodoService(uc)

	// ---- 6. Create handler ----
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
