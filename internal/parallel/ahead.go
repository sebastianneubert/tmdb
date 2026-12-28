// Package parallel makes several requests at the same time.
package parallel

// Limit is the number of requests at the same time.
const Limit = 8

// Ahead gets a value for every item, several at the same time, and returns them in the order of the
// items. Only get runs in other goroutines, so the rest of a loop can stay as it is.
type Ahead[T, R any] struct {
	items   []T // not started yet
	get     func(T) (R, error)
	started []chan result[R]
}

type result[R any] struct {
	value R
	err   error
}

// NewAhead prepares the requests. The first ones start with the first call of Next.
func NewAhead[T, R any](items []T, get func(T) (R, error)) *Ahead[T, R] {
	return &Ahead[T, R]{items: items, get: get}
}

// Next returns the value for the next item. It must not be called more often than there are items.
//
// needed is the number of values that the caller will ask for in any case, including this one. If a
// loop ends after 40 matches and has 38, it needs at least two more. No other requests are started,
// so there are never more than without Ahead. None is left at the end either: every call takes one
// away and needed gets smaller by one at most, so not more than needed can be running.
func (a *Ahead[T, R]) Next(needed int) (R, error) {
	for len(a.items) > 0 && len(a.started) < max(1, min(needed, Limit)) {
		item, done := a.items[0], make(chan result[R], 1)
		a.items = a.items[1:]
		a.started = append(a.started, done)
		go func() {
			value, err := a.get(item)
			done <- result[R]{value, err}
		}()
	}
	next := <-a.started[0]
	a.started = a.started[1:]
	return next.value, next.err
}
