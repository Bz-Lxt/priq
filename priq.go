package priq

import (
	"container/heap"
	"errors"
	"sync"
)

// ErrEmptyValue is returned when Push is called with an empty value.
var ErrEmptyValue = errors.New("priq: empty value")

type item struct {
	priority int
	value    string
	seq      int64
}

type store []item

func (s store) Len() int { return len(s) }

func (s store) Less(i, j int) bool {
	if s[i].priority != s[j].priority {
		return s[i].priority < s[j].priority
	}
	return s[i].seq < s[j].seq
}

func (s store) Swap(i, j int) { s[i], s[j] = s[j], s[i] }

func (s *store) Push(x any) {
	*s = append(*s, x.(item))
}

func (s *store) Pop() any {
	old := *s
	n := len(old)
	it := old[n-1]
	*s = old[:n-1]
	return it
}

// Q is a min-heap of strings; equal priority stays FIFO.
type Q struct {
	mu      sync.Mutex
	data    store
	next    int64
	scratch []string
}

// New creates an empty priority queue.
func New() *Q {
	q := &Q{data: make(store, 0)}
	heap.Init(&q.data)
	return q
}

// Push inserts value with the given priority.
func (q *Q) Push(priority int, value string) error {
	if value == "" {
		return ErrEmptyValue
	}
	q.mu.Lock()
	defer q.mu.Unlock()
	heap.Push(&q.data, item{priority: priority, value: value, seq: q.next})
	q.next++
	return nil
}

// Pop removes and returns the next item.
func (q *Q) Pop() (value string, priority int, ok bool) {
	q.mu.Lock()
	defer q.mu.Unlock()
	if q.data.Len() == 0 {
		return "", 0, false
	}
	it := heap.Pop(&q.data).(item)
	return it.value, it.priority, true
}

// Peek returns the next item without removing it.
func (q *Q) Peek() (value string, priority int, ok bool) {
	q.mu.Lock()
	defer q.mu.Unlock()
	if q.data.Len() == 0 {
		return "", 0, false
	}
	it := q.data[0]
	return it.value, it.priority, true
}

// Len returns the number of items.
func (q *Q) Len() int {
	q.mu.Lock()
	defer q.mu.Unlock()
	return q.data.Len()
}

// Values returns the queued values in dequeue order.
func (q *Q) Values() []string {
	q.mu.Lock()
	defer q.mu.Unlock()
	tmp := make(store, len(q.data))
	copy(tmp, q.data)
	n := len(tmp)
	if cap(q.scratch) < n {
		q.scratch = make([]string, n)
	} else {
		q.scratch = q.scratch[:n]
	}
	for i := 0; i < n; i++ {
		it := heap.Pop(&tmp).(item)
		q.scratch[i] = it.value
	}
	return q.scratch
}
