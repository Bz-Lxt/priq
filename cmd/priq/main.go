package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/Bz-Lxt/priq"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: priq prio:value [prio:value...]")
		os.Exit(1)
	}
	q := priq.New()
	for _, arg := range os.Args[1:] {
		prioRaw, value, ok := strings.Cut(arg, ":")
		if !ok {
			fmt.Fprintln(os.Stderr, "each argument must be prio:value")
			os.Exit(1)
		}
		prio, err := strconv.Atoi(prioRaw)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		if err := q.Push(prio, value); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	}
	for q.Len() > 0 {
		v, p, ok := q.Pop()
		if !ok {
			break
		}
		fmt.Printf("%d:%s\n", p, v)
	}
}
