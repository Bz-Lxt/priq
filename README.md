# priq

整数最小堆优先级队列，数字越小越先出队，同优先级保持 FIFO。

```go
q := priq.New()
_ = q.Push(2, "a")
_ = q.Push(1, "b")
v, prio, ok := q.Pop()
```

演示：`go run ./cmd/priq 2:a 1:b 1:c`。
