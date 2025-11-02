package http_test

import (
	"bytes"
	"encoding/json"
	"example.com/goa-todo/internal/infrastructure/db/memory"
	iface "example.com/goa-todo/internal/interface/http"
	"net/http"
	"net/http/httptest"
	"testing"

	todohttp "example.com/goa-todo/gen/http/todos/server"
	todogen "example.com/goa-todo/gen/todos"

	"example.com/goa-todo/internal/usecase"
	goahttp "goa.design/goa/v3/http"
)

func newServer() http.Handler {
	repo := memory.NewInMemoryTodoRepo()
	uc := usecase.NewTodoUsecase(repo)
	svc := iface.NewTodoService(uc)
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

	return mux
}

func TestCreateAndGetHTTP(t *testing.T) {
	srv := newServer()

	// create
	body := map[string]string{"title": "write tests"}
	b, _ := json.Marshal(body)
	req := httptest.NewRequest(http.MethodPost, "/todos", bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	srv.ServeHTTP(w, req)
	if w.Code != http.StatusCreated {
		t.Fatalf("create status = %d", w.Code)
	}
	var res struct{ ID string }
	_ = json.Unmarshal(w.Body.Bytes(), &res)

	// get
	req2 := httptest.NewRequest(http.MethodGet, "/todos/"+res.ID, nil)
	w2 := httptest.NewRecorder()
	srv.ServeHTTP(w2, req2)
	if w2.Code != http.StatusOK {
		t.Fatalf("get status = %d", w2.Code)
	}
}
