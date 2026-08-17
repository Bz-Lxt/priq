package priq_test

import (
	"fmt"
	"sync"
	"testing"

	"github.com/Bz-Lxt/priq"
)

func TestParallelEnqueueKeepsSetAndPriority(t *testing.T) {
	q := priq.New()
	if err := q.Push(0, "s0"); err != nil {
		t.Fatal(err)
	}
	if err := q.Push(0, "s1"); err != nil {
		t.Fatal(err)
	}
	if err := q.Push(0, "s2"); err != nil {
		t.Fatal(err)
	}
	const n = 200
	start := make(chan struct{})
	var wg sync.WaitGroup
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			<-start
			if err := q.Push(i%7, fmt.Sprintf("v%d", i)); err != nil {
				t.Error(err)
			}
		}(i)
	}
	close(start)
	wg.Wait()

	type rec struct {
		value    string
		priority int
	}
	got := make([]rec, 0, n)
	for {
		v, p, ok := q.Pop()
		if !ok {
			break
		}
		got = append(got, rec{value: v, priority: p})
	}
	if len(got) != n+3 {
		t.Fatalf("popped %d want %d", len(got), n+3)
	}

	seen := make(map[string]bool, n)
	for i, it := range got {
		if i > 0 && it.priority < got[i-1].priority {
			t.Fatalf("priority rose backwards at %d: %d then %d", i, got[i-1].priority, it.priority)
		}
		if it.value == "s0" || it.value == "s1" || it.value == "s2" {
			if it.priority != 0 {
				t.Fatalf("%s has priority %d want 0", it.value, it.priority)
			}
		} else {
			var idx int
			if _, err := fmt.Sscanf(it.value, "v%d", &idx); err != nil {
				t.Fatalf("value %q: %v", it.value, err)
			}
			if it.priority != idx%7 {
				t.Fatalf("%s has priority %d want %d", it.value, it.priority, idx%7)
			}
		}
		if seen[it.value] {
			t.Fatalf("duplicate %s", it.value)
		}
		seen[it.value] = true
	}
	for _, name := range []string{"s0", "s1", "s2"} {
		if !seen[name] {
			t.Fatalf("missing %s", name)
		}
	}
	for i := 0; i < n; i++ {
		name := fmt.Sprintf("v%d", i)
		if !seen[name] {
			t.Fatalf("missing %s", name)
		}
	}
	pos := make(map[string]int, len(got))
	for i, it := range got {
		pos[it.value] = i
	}
	if pos["s0"] > pos["s1"] || pos["s1"] > pos["s2"] {
		t.Fatalf("same-priority order inverted: s0=%d s1=%d s2=%d", pos["s0"], pos["s1"], pos["s2"])
	}
}
