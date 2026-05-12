package resilience

import (
	"time"

	"github.com/sony/gobreaker"
)

// CircuitBreakerWrapper is an interface for wrapping unstable function calls
type CircuitBreakerWrapper interface {
	Execute(req func() (interface{}, error)) (interface{}, error)
}

type circuitBreaker struct {
	cb *gobreaker.CircuitBreaker
}

// NewCircuitBreaker creates a new circuit breaker instance
func NewCircuitBreaker(name string, maxFailures uint32, timeout time.Duration) CircuitBreakerWrapper {
	settings := gobreaker.Settings{
		Name: name,
		MaxRequests: 1, // Number of requests allowed when in half-open state
		Interval:    0, // Cyclic period of the closed state for clearing counts. 0 means clear only when state changes.
		Timeout:     timeout, // How long to stay in open state before switching to half-open
		ReadyToTrip: func(counts gobreaker.Counts) bool {
			return counts.ConsecutiveFailures >= maxFailures
		},
	}
	return &circuitBreaker{
		cb: gobreaker.NewCircuitBreaker(settings),
	}
}

// Execute wraps a function with circuit breaker
func (c *circuitBreaker) Execute(req func() (interface{}, error)) (interface{}, error) {
	return c.cb.Execute(req)
}
