package parallel_test

import (
	"errors"
	"fmt"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/sebastianneubert/tmdb/internal/parallel"
)

func numbers(n int) []int {
	items := make([]int, n)
	for i := range items {
		items[i] = i
	}
	return items
}

// Every request takes a second, so the clock of synctest shows how many ran at the same time.
func TestAheadIsParallelAndKeepsTheOrder(t *testing.T) {
	for _, tt := range []struct {
		items, needed int
		want          time.Duration
	}{
		{16, 16, 2 * time.Second}, // not more than Limit at the same time
		{16, 2, 8 * time.Second},  // never more than needed
		{3, 1, 3 * time.Second},
		{3, 0, 3 * time.Second}, // at least the one that is asked for
	} {
		t.Run(fmt.Sprintf("%d items, %d needed", tt.items, tt.needed), func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				start := time.Now()
				ahead := parallel.NewAhead(numbers(tt.items), func(i int) (int, error) {
					time.Sleep(time.Second)
					return i * 10, nil
				})
				for i := range tt.items {
					if got, err := ahead.Next(min(tt.needed, tt.items-i)); got != i*10 || err != nil {
						t.Errorf("value %d = %d, %v", i, got, err)
					}
				}
				if took := time.Since(start); took != tt.want {
					t.Errorf("took %v, want %v", took, tt.want)
				}
			})
		})
	}
}

func TestAheadWithDifferentDurations(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		failed := errors.New("failed")
		ahead := parallel.NewAhead(numbers(5), func(i int) (int, error) {
			time.Sleep(time.Duration(5-i) * time.Second) // the last one is the fastest
			if i == 2 {
				return 0, failed
			}
			return i, nil
		})
		for i := range 5 {
			got, err := ahead.Next(5 - i)
			if (err != nil) != (i == 2) || err == nil && got != i {
				t.Errorf("value %d = %d, %v", i, got, err)
			}
		}
	})
}

// The loops of the commands stop at a number of matches. For every combination of matches and other
// movies, the same requests have to be made as one after another, and none may still run at the end.
func TestAheadLeavesNoRequestsBehind(t *testing.T) {
	const items = 11 // more than Limit
	synctest.Test(t, func(t *testing.T) {
		for limit := 1; limit <= items; limit++ {
			for pattern := range 1 << items {
				matches := func(i int) bool { return pattern>>i&1 == 1 }

				sequential := 0
				for found := 0; sequential < items && found < limit; sequential++ {
					if matches(sequential) {
						found++
					}
				}

				var started, finished atomic.Int32
				ahead := parallel.NewAhead(numbers(items), func(i int) (int, error) {
					started.Add(1)
					time.Sleep(time.Duration(i%3+1) * time.Second)
					finished.Add(1)
					return i, nil
				})
				found := 0
				for i := 0; i < items && found < limit; i++ {
					if got, _ := ahead.Next(limit - found); matches(got) {
						found++
					}
				}
				atEnd := finished.Load()
				synctest.Wait() // a request that is left would be counted now
				if int(started.Load()) != sequential || int(atEnd) != sequential {
					t.Fatalf("limit %d, pattern %b: %d requests, %d finished at the end, want %d", limit, pattern, started.Load(), atEnd, sequential)
				}
			}
		}
	})
}
