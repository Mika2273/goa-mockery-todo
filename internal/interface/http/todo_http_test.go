package http

import (
	"context"
	"errors"
	"testing"
	"unsafe"

	todogen "example.com/goa-todo/gen/todos"
	"example.com/goa-todo/internal/usecase"
)

// ---- Test double (fake) ----

// fakeTodo represents the entity returned by the usecase in your app.
// We only need the fields your handler reads.
type fakeTodo struct {
	ID    int
	Title string
	Done  bool
}

// fakeUC mimics the methods used by the handler.
type fakeUC struct {
	// configurable behavior:
	listFn     func(ctx context.Context) ([]fakeTodo, error)
	getFn      func(ctx context.Context, id int) (fakeTodo, error)
	createFn   func(ctx context.Context, title string) (int, error)
	renameFn   func(ctx context.Context, id int, title string) error
	completeFn func(ctx context.Context, id int) error
	deleteFn   func(ctx context.Context, id int) error
}

// The handler expects *usecase.TodoUsecase with these methods;
// we give fakeUC the same methods so the handler can call them.

func (f *fakeUC) List(ctx context.Context) ([]fakeTodo, error) {
	return f.listFn(ctx)
}
func (f *fakeUC) Get(ctx context.Context, id int) (fakeTodo, error) {
	return f.getFn(ctx, id)
}
func (f *fakeUC) Create(ctx context.Context, title string) (int, error) {
	return f.createFn(ctx, title)
}
func (f *fakeUC) Rename(ctx context.Context, id int, title string) error {
	return f.renameFn(ctx, id, title)
}
func (f *fakeUC) Complete(ctx context.Context, id int) error {
	return f.completeFn(ctx, id)
}
func (f *fakeUC) Delete(ctx context.Context, id int) error {
	return f.deleteFn(ctx, id)
}

// unsafeCastUC converts our fake to the concrete field type required by the handler.
// This is confined to tests and avoids changing production code.
func unsafeCastUC(f *fakeUC) *usecase.TodoUsecase {
	return (*usecase.TodoUsecase)(unsafe.Pointer(f))
}

// ---- Tests ----

func TestList_Success(t *testing.T) {
	f := &fakeUC{
		listFn: func(ctx context.Context) ([]fakeTodo, error) {
			return []fakeTodo{
				{ID: 1, Title: "A", Done: false},
				{ID: 2, Title: "B", Done: true},
			}, nil
		},
	}
	h := &TodoHandler{uc: unsafeCastUC(f)}

	got, err := h.List(context.Background())
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}

	if len(got) != 2 {
		t.Fatalf("expected 2 todos, got %d", len(got))
	}
	if got[0].ID != 1 || got[0].Title != "A" || got[0].Done != false {
		t.Errorf("unexpected first todo: %+v", got[0])
	}
	if got[1].ID != 2 || got[1].Title != "B" || got[1].Done != true {
		t.Errorf("unexpected second todo: %+v", got[1])
	}
}

func TestGet_Success(t *testing.T) {
	f := &fakeUC{
		getFn: func(ctx context.Context, id int) (fakeTodo, error) {
			if id != 42 {
				return fakeTodo{}, errors.New("not found")
			}
			return fakeTodo{ID: 42, Title: "Answer", Done: true}, nil
		},
	}
	h := &TodoHandler{uc: unsafeCastUC(f)}

	got, err := h.Get(context.Background(), &todogen.GetPayload{ID: 42})
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	if got.ID != 42 || got.Title != "Answer" || got.Done != true {
		t.Errorf("unexpected todo: %+v", got)
	}
}

func TestGet_NotFound(t *testing.T) {
	f := &fakeUC{
		getFn: func(ctx context.Context, id int) (fakeTodo, error) {
			return fakeTodo{}, errors.New("boom")
		},
	}
	h := &TodoHandler{uc: unsafeCastUC(f)}

	_, err := h.Get(context.Background(), &todogen.GetPayload{ID: 999})
	if err == nil {
		t.Fatalf("expected error, got nil")
	}
	// Handler should translate to a NotFound error via todogen.MakeNotFound.
	// We can only assert non-nil here because error type comes from goa.
}

func TestCreate_Success(t *testing.T) {
	f := &fakeUC{
		createFn: func(ctx context.Context, title string) (int, error) {
			if title != "new one" {
				return 0, errors.New("bad title")
			}
			return 101, nil
		},
	}
	h := &TodoHandler{uc: unsafeCastUC(f)}

	got, err := h.Create(context.Background(), &todogen.TodoPayload{Title: "new one"})
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if got.ID != 101 {
		t.Errorf("expected ID 101, got %d", got.ID)
	}
}

func TestRename_Delegates(t *testing.T) {
	called := false
	f := &fakeUC{
		renameFn: func(ctx context.Context, id int, title string) error {
			called = (id == 7 && title == "renamed")
			return nil
		},
	}
	h := &TodoHandler{uc: unsafeCastUC(f)}

	if err := h.Rename(context.Background(), &todogen.RenamePayload{ID: 7, Title: "renamed"}); err != nil {
		t.Fatalf("Rename() error = %v", err)
	}
	if !called {
		t.Fatalf("expected usecase.Rename to be called with correct args")
	}
}

func TestComplete_Delegates(t *testing.T) {
	called := false
	f := &fakeUC{
		completeFn: func(ctx context.Context, id int) error {
			called = (id == 5)
			return nil
		},
	}
	h := &TodoHandler{uc: unsafeCastUC(f)}

	if err := h.Complete(context.Background(), &todogen.CompletePayload{ID: 5}); err != nil {
		t.Fatalf("Complete() error = %v", err)
	}
	if !called {
		t.Fatalf("expected usecase.Complete to be called")
	}
}

func TestDelete_Delegates(t *testing.T) {
	called := false
	f := &fakeUC{
		deleteFn: func(ctx context.Context, id int) error {
			called = (id == 3)
			return nil
		},
	}
	h := &TodoHandler{uc: unsafeCastUC(f)}

	if err := h.Delete(context.Background(), &todogen.DeletePayload{ID: 3}); err != nil {
		t.Fatalf("Delete() error = %v", err)
	}
	if !called {
		t.Fatalf("expected usecase.Delete to be called")
	}
}
