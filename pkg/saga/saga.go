package saga

import (
	"context"
	"fmt"
)

// StepStatus represents the status of a saga step
type StepStatus string

const (
	StatusPending     StepStatus = "pending"
	StatusRunning     StepStatus = "running"
	StatusCompleted   StepStatus = "completed"
	StatusFailed      StepStatus = "failed"
	StatusCompensated StepStatus = "compensated"
)

// Step represents a single step in a saga
type Step struct {
	Name       string
	Execute    func(ctx context.Context, data interface{}) error
	Compensate func(ctx context.Context, data interface{}) error
}

// Saga orchestrates distributed transactions
type Saga struct {
	name   string
	steps  []Step
	status []StepStatus
}

// New creates a new saga
func New(name string) *Saga {
	return &Saga{name: name, steps: []Step{}, status: []StepStatus{}}
}

// AddStep adds a step to the saga
func (s *Saga) AddStep(step Step) *Saga {
	s.steps = append(s.steps, step)
	s.status = append(s.status, StatusPending)
	return s
}

// Execute runs all steps, compensating on failure
func (s *Saga) Execute(ctx context.Context, data interface{}) error {
	for i, step := range s.steps {
		s.status[i] = StatusRunning

		if err := step.Execute(ctx, data); err != nil {
			s.status[i] = StatusFailed
			s.compensate(ctx, data, i-1)
			return fmt.Errorf("saga %s failed at step %s: %w", s.name, step.Name, err)
		}

		s.status[i] = StatusCompleted
	}
	return nil
}

func (s *Saga) compensate(ctx context.Context, data interface{}, fromIndex int) {
	for i := fromIndex; i >= 0; i-- {
		if s.steps[i].Compensate != nil {
			_ = s.steps[i].Compensate(ctx, data)
			s.status[i] = StatusCompensated
		}
	}
}

// GetStatus returns the status of all steps
func (s *Saga) GetStatus() map[string]StepStatus {
	result := make(map[string]StepStatus)
	for i, step := range s.steps {
		result[step.Name] = s.status[i]
	}
	return result
}
