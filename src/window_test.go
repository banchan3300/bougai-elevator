package main

import (
	"testing"
	"time"
)

func TestWaitWindows(t *testing.T) {
	run := func(grace time.Duration, states ...bool) (bool, int) {
		n := 0
		seen := waitWindows(func() bool { n++; return n <= len(states) && states[n-1] }, grace, time.Millisecond)
		return seen, n
	}
	// a short silence is not the end
	if seen, n := run(0, true, false, false, true, true); !seen || n != 8 {
		t.Fatal("ended too early or too late", seen, n)
	}
	// windows that appear late, after the first process has gone
	if seen, _ := run(200*time.Millisecond, false, false, false, false, false, true); !seen {
		t.Fatal("late windows were missed")
	}
	if seen, n := run(0); seen || n != 3 {
		t.Fatal("normal end", seen, n)
	}
}
