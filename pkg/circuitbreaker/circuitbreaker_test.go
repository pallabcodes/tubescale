package circuitbreaker_test

import (
	"errors"
	"testing"
	"time"

	"github.com/tubescale/pkg/circuitbreaker"
)

func TestCircuitBreaker_ClosedState(t *testing.T) {
	cb := circuitbreaker.New("test", circuitbreaker.Config{
		MaxFailures: 3,
		Timeout:     100 * time.Millisecond,
	})

	// Should start in closed state
	if cb.State() != circuitbreaker.StateClosed {
		t.Fatalf("Expected closed state, got %s", cb.State())
	}

	// Successful requests should keep it closed
	for i := 0; i < 5; i++ {
		err := cb.Execute(func() error { return nil })
		if err != nil {
			t.Fatalf("Expected nil error, got %v", err)
		}
	}

	if cb.State() != circuitbreaker.StateClosed {
		t.Fatalf("Expected closed state after success, got %s", cb.State())
	}
}

func TestCircuitBreaker_OpensAfterFailures(t *testing.T) {
	cb := circuitbreaker.New("test", circuitbreaker.Config{
		MaxFailures: 3,
		Timeout:     100 * time.Millisecond,
	})

	testErr := errors.New("test error")

	// Fail 3 times to open circuit
	for i := 0; i < 3; i++ {
		_ = cb.Execute(func() error { return testErr })
	}

	if cb.State() != circuitbreaker.StateOpen {
		t.Fatalf("Expected open state after 3 failures, got %s", cb.State())
	}

	// Requests should fail immediately
	err := cb.Execute(func() error { return nil })
	if !errors.Is(err, circuitbreaker.ErrCircuitOpen) {
		t.Fatalf("Expected ErrCircuitOpen, got %v", err)
	}
}

func TestCircuitBreaker_HalfOpenAfterTimeout(t *testing.T) {
	cb := circuitbreaker.New("test", circuitbreaker.Config{
		MaxFailures:         2,
		Timeout:             50 * time.Millisecond,
		MaxHalfOpenRequests: 1,
	})

	testErr := errors.New("test error")

	// Open the circuit
	_ = cb.Execute(func() error { return testErr })
	_ = cb.Execute(func() error { return testErr })

	if cb.State() != circuitbreaker.StateOpen {
		t.Fatalf("Expected open state, got %s", cb.State())
	}

	// Wait for timeout
	time.Sleep(60 * time.Millisecond)

	// Next request should move to half-open
	err := cb.Execute(func() error { return nil })
	if err != nil {
		t.Fatalf("Expected nil error in half-open, got %v", err)
	}

	// Should be closed after successful half-open request
	if cb.State() != circuitbreaker.StateClosed {
		t.Fatalf("Expected closed state after half-open success, got %s", cb.State())
	}
}

func TestCircuitBreaker_Reset(t *testing.T) {
	cb := circuitbreaker.New("test", circuitbreaker.Config{
		MaxFailures: 1,
		Timeout:     1 * time.Hour,
	})

	// Open the circuit
	_ = cb.Execute(func() error { return errors.New("error") })

	if cb.State() != circuitbreaker.StateOpen {
		t.Fatalf("Expected open state, got %s", cb.State())
	}

	// Reset
	cb.Reset()

	if cb.State() != circuitbreaker.StateClosed {
		t.Fatalf("Expected closed state after reset, got %s", cb.State())
	}
}
