package priq_test

import (
	"testing"

	"github.com/Bz-Lxt/priq"
)

func TestListedItemsDoNotAliasAcrossCalls(t *testing.T) {
	q := priq.New()
	if err := q.Push(2, "a"); err != nil {
		t.Fatal(err)
	}
	if err := q.Push(1, "b"); err != nil {
		t.Fatal(err)
	}
	first := q.Values()
	second := q.Values()
	if len(first) < 2 {
		t.Fatalf("got %v", first)
	}
	first[0] = "mutated"
	if second[0] == "mutated" {
		t.Fatalf("caller edit leaked into the other listing: %v", second)
	}
}
