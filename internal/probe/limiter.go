// Package probe performs bounded, rate-limited network probing of LAN
// hosts.
package probe

import (
	"context"
	"sync"
)

const (
	// DefaultConcurrency is the dial concurrency used when the caller
	// passes a non-positive value to NewLimiter.
	DefaultConcurrency = 128
	// MaxConcurrency is the hard cap on concurrent dials. A bug in the
	// caller must not be able to flood the LAN.
	MaxConcurrency = 256
)

// Limiter bounds the number of functions running concurrently through Do.
// It is a weighted semaphore implemented as a buffered channel; the zero
// value is not usable — construct with NewLimiter.
type Limiter struct {
	sem chan struct{}
}

// NewLimiter returns a Limiter allowing at most n concurrent executions.
// n <= 0 selects the default of 128; n > 256 is clamped down to 256.
func NewLimiter(n int) *Limiter {
	if n <= 0 {
		n = DefaultConcurrency
	}
	if n > MaxConcurrency {
		n = MaxConcurrency
	}
	return &Limiter{sem: make(chan struct{}, n)}
}

// Do runs f once a concurrency slot is available, holding the slot for the
// duration of f. If ctx is cancelled while waiting for a slot, Do returns
// ctx.Err() without running f. A panic in f still releases the slot and
// propagates to the caller of Do.
//
// Do not call Do or Go from f: the slot is held until f returns, so a nested
// acquire deadlocks once every slot is taken.
func (l *Limiter) Do(ctx context.Context, f func()) error {
	select {
	case l.sem <- struct{}{}:
		defer func() { <-l.sem }()
		f()
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// Go runs f in a new goroutine once a concurrency slot is available, and
// releases the slot when f returns. The caller blocks until that slot is
// acquired or ctx is cancelled, so a loop over a port list keeps at most one
// waiting goroutine plus one goroutine per in-flight dial. Pending
// goroutines follow the dial budget, not the length of the port list.
//
// wg is incremented before the goroutine starts. The caller must Wait only
// after Go has returned. A panic in f releases the slot, marks the WaitGroup
// done, and then propagates inside the goroutine. Do not call Do or Go from f.
func (l *Limiter) Go(ctx context.Context, wg *sync.WaitGroup, f func()) error {
	select {
	case l.sem <- struct{}{}:
	case <-ctx.Done():
		return ctx.Err()
	}
	// The slot and a cancelled ctx can become ready together. Drop the slot
	// without starting f so a port that has not dialed is not launched.
	if err := ctx.Err(); err != nil {
		<-l.sem
		return err
	}
	wg.Add(1)
	go func() {
		defer wg.Done()
		defer func() { <-l.sem }()
		f()
	}()
	return nil
}
