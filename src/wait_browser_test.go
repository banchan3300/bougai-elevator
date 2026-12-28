package main

import (
	"testing"
	"time"
)

func TestWaitBrowser(t *testing.T) {
	run := func(seq []int, end int) (stays, polls int) {
		ended := make(chan error, 1)
		waitBrowser(ended, func() (int, bool) {
			i := min(polls, len(seq)-1)
			polls++
			if polls == end {
				ended <- nil
			}
			return max(seq[i], 0), seq[i] >= 0
		}, time.Millisecond, func() { stays++; ended <- nil })
		return
	}
	// Windows closed, browser stays: it is asked to close.
	if s, _ := run([]int{0, 2, 2, 0}, 0); s != 1 {
		t.Fatal("left running", s)
	}
	// Not yet open, short gaps and no answer (-1) are not closed windows.
	if s, _ := run([]int{0, 0, 0, 0, 0, 0, 0, 0, 0, 2, 0, 0, 0, 2, -1, -1, -1, -1, -1, -1, -1, -1, 2}, 40); s != 0 {
		t.Fatal("closed too early")
	}
}
