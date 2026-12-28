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
	mu   sync.Mutex
	next time.Time
}

// wait blocks until it is the turn of the caller.
func (p *pacer) wait() {
	p.mu.Lock()
	start := time.Now()
	if p.next.After(start) {
		start = p.next
	}
	p.next = start.Add(requestInterval)
	p.mu.Unlock()
	time.Sleep(time.Until(start))
}

// pause lets all requests that have no turn yet wait at least for a time.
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

		delay := retryDelay << retry
		if seconds, err := strconv.Atoi(resp.Header.Get("Retry-After")); err == nil {
			delay = time.Duration(seconds) * time.Second
		}
		if delay > maxRetryDelay {
			return resp, nil
		}
		resp.Body.Close()
		c.pacer.pause(delay)
	}
}
