package usecase

import (
	"errors"
	"testing"

	"example.com/goa-todo/internal/domain"
)

type fakeRepo struct {
	m map[string]*domain.Todo
}

func newFakeRepo() *fakeRepo { return &fakeRepo{m: map[string]*domain.Todo{}} }

func (r *fakeRepo) Save(t *domain.Todo) error { r.m[t.ID] = t; return nil }
func (r *fakeRepo) FindByID(id string) (*domain.Todo, error) {
	if v, ok := r.m[id]; ok {
		return v, nil
	}
	return nil, errors.New("not found")
}
func (r *fakeRepo) FindAll() ([]*domain.Todo, error) {
	out := make([]*domain.Todo, 0, len(r.m))
	for _, v := range r.m {
		out = append(out, v)
	}
	return out, nil
}
func (r *fakeRepo) Delete(id string) error { delete(r.m, id); return nil }

func TestCreateAndGet(t *testing.T) {
	uc := NewTodoUsecase(newFakeRepo())

	id, err := uc.Create("task")
	if err != nil {
		t.Fatalf("create error: %v", err)
	}

	got, err := uc.Get(id)
	if err != nil || got.Title != "task" || got.Done {
		t.Fatalf("get mismatch: %+v, err=%v", got, err)
	}
}

func TestListAndDelete(t *testing.T) {
	uc := NewTodoUsecase(newFakeRepo())
	id1, _ := uc.Create("a")
	id2, _ := uc.Create("b")

	list, _ := uc.List()
	if len(list) != 2 {
		t.Fatalf("expected 2, got %d", len(list))
	}

	if err := uc.Delete(id1); err != nil {
		t.Fatal(err)
	}
	list, _ = uc.List()
	if len(list) != 1 || list[0].ID != id2 {
		t.Fatal("delete/list failed")
	}
}
