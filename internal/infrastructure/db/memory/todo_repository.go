package memory

import (
	"errors"
	"example.com/goa-todo/internal/repository"
	"sync"

	"example.com/goa-todo/internal/domain"
)

var _ repository.TodoRepository = (*InMemoryTodoRepo)(nil)

type InMemoryTodoRepo struct {
	mu sync.RWMutex
	m  map[string]*domain.Todo
}

func NewInMemoryTodoRepo() *InMemoryTodoRepo {
	return &InMemoryTodoRepo{m: map[string]*domain.Todo{}}
}

func (r *InMemoryTodoRepo) Save(t *domain.Todo) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	cp := *t
	r.m[t.ID] = &cp
	return nil
}

func (r *InMemoryTodoRepo) FindByID(id string) (*domain.Todo, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	if v, ok := r.m[id]; ok {
		cp := *v
		return &cp, nil
	}
	return nil, errors.New("not found")
}

func (r *InMemoryTodoRepo) FindAll() ([]*domain.Todo, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]*domain.Todo, 0, len(r.m))
	for _, v := range r.m {
		cp := *v
		out = append(out, &cp)
	}
	return out, nil
}

func (r *InMemoryTodoRepo) Delete(id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.m, id)
	return nil
}
