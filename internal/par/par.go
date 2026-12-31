// Package par runs independent pieces of work on all processors. The
// callers keep each result at its index and join them in order, so the
// output does not depend on which piece finishes first.
package par

import (
	"runtime"
	"sync"
)

// For calls f(i) for every i in [0, n), at most GOMAXPROCS at a time, and
// returns when all have returned.
func For(n int, f func(i int)) {
	workers := min(runtime.GOMAXPROCS(0), n)
	if workers <= 1 {
		for i := range n {
			f(i)
		}
		return
	}
	next := make(chan int)
	var wg sync.WaitGroup
	for range workers {
		wg.Go(func() {
			for i := range next {
				f(i)
			}
		})
	}
	for i := range n {
		next <- i
	}
	close(next)
	wg.Wait()
}
