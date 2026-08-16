package priq

import (
	"errors"
	"testing"
)

func TestPopOrder(t *testing.T) {
	q := New()
	if err := q.Push(2, "a"); err != nil {
		t.Fatal(err)
	}
	if err := q.Push(1, "b"); err != nil {
		t.Fatal(err)
	}
	if err := q.Push(1, "c"); err != nil {
		t.Fatal(err)
	}
	v1, p1, ok := q.Pop()
	if !ok || v1 != "b" || p1 != 1 {
		t.Fatalf("first pop got %q %d %v", v1, p1, ok)
	}
	v2, p2, ok := q.Pop()
	if !ok || v2 != "c" || p2 != 1 {
		t.Fatalf("second pop got %q %d %v", v2, p2, ok)
	}
	v3, p3, ok := q.Pop()
	if !ok || v3 != "a" || p3 != 2 {
		t.Fatalf("third pop got %q %d %v", v3, p3, ok)
	}
}

func TestEmptyPeekPop(t *testing.T) {
	q := New()
	if _, _, ok := q.Peek(); ok {
		t.Fatal("empty Peek should be false")
	}
	if _, _, ok := q.Pop(); ok {
		t.Fatal("empty Pop should be false")
	}
	if q.Len() != 0 {
		t.Fatalf("Len=%d want 0", q.Len())
	}
}

func TestEmptyValue(t *testing.T) {
	q := New()
	err := q.Push(1, "")
	if !errors.Is(err, ErrEmptyValue) {
		t.Fatalf("want ErrEmptyValue, got %v", err)
	}
}

func TestPeekDoesNotRemove(t *testing.T) {
	q := New()
	if err := q.Push(3, "x"); err != nil {
		t.Fatal(err)
	}
	v, p, ok := q.Peek()
	if !ok || v != "x" || p != 3 {
		t.Fatalf("Peek got %q %d %v", v, p, ok)
	}
	if q.Len() != 1 {
		t.Fatalf("Len after Peek=%d", q.Len())
	}
}
