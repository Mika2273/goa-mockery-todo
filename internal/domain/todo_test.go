package domain

import "testing"

func TestNewTodo(t *testing.T) {
	todo, err := NewTodo("hello")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if todo.Title != "hello" || todo.Done {
		t.Fatalf("invalid default values: %+v", todo)
	}
}

func TestNewTodo_EmptyTitle(t *testing.T) {
	_, err := NewTodo("")
	if err == nil {
		t.Fatal("expected error for empty title")
	}
}

func TestRename(t *testing.T) {
	todo, _ := NewTodo("a")
	if err := todo.Rename("new"); err != nil {
		t.Fatalf("rename failed: %v", err)
	}
	if todo.Title != "new" {
		t.Fatalf("title not updated")
	}
}
