package api

import (
	"net/http"
	"strconv"
	"sync"
	"time"
)

const (
	// requestInterval is the time between the start of two requests, i.e. at most 40 per second.
	// TMDb rejects requests above a limit, which is said to be 40 to 50 per second.
	requestInterval = 25 * time.Millisecond

	maxRetries    = 3
	retryDelay    = 500 * time.Millisecond // doubled for every retry
	maxRetryDelay = 10 * time.Second
)

// pacer decides when the next request may start.
type pacer struct {
	turn sync.Mutex // held by the one that waits, the others have no start time yet

	mu   sync.Mutex
	next time.Time // no request starts before
}

// wait blocks until the caller may start a request. A pause that begins in the meantime counts too.
func (p *pacer) wait() {
	p.turn.Lock()
	defer p.turn.Unlock()
	for {
		rest := p.start()
		if rest <= 0 {
			return
		}
		time.Sleep(rest)
	}
}

// start reserves the time for a request if it may start now. Otherwise it returns the time to wait.
func (p *pacer) start() time.Duration {
	p.mu.Lock()
	defer p.mu.Unlock()
	rest := time.Until(p.next)
	if rest <= 0 {
		p.next = time.Now().Add(requestInterval)
	}
	return rest
}

// pause holds back all requests that have not started yet.
func (p *pacer) pause(delay time.Duration) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if until := time.Now().Add(delay); until.After(p.next) {
		p.next = until
	}
}

// send makes a request. If TMDb says that there were too many, it waits and tries again.
func (c *Client) send(req *http.Request) (*http.Response, error) {
	for retry := 0; ; retry++ {
		c.pacer.wait()
		resp, err := c.httpClient.Do(req)
		if err != nil || resp.StatusCode != http.StatusTooManyRequests || retry == maxRetries {
			return resp, err
		}

		delay, ok := retryAfter(resp.Header)
		if !ok {
			delay = retryDelay << retry
		}
		if delay > maxRetryDelay {
			return resp, nil
		}
		resp.Body.Close()
		c.pacer.pause(delay)
	}
}

// retryAfter returns how long TMDb wants us to wait, and false if it does not say so. The header
// contains seconds or a date.
func retryAfter(header http.Header) (time.Duration, bool) {
	value := header.Get("Retry-After")
	if seconds, err := strconv.Atoi(value); err == nil && seconds >= 0 {
		return time.Duration(min(seconds, 3600)) * time.Second, true
	}
	until, err := http.ParseTime(value)
	if err != nil {
		return 0, false
	}
	now, err := http.ParseTime(header.Get("Date")) // the clock of this computer can be wrong
	if err != nil {
		now = time.Now()
	}
	return max(0, until.Sub(now)), true
}
