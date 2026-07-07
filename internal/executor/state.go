package executor

import "errors"

type StepState string

const (
	StatePending    StepState = "Pending"
	StateReady      StepState = "Ready"
	StateRunning    StepState = "Running"
	StateSucceeded  StepState = "Succeeded"
	StateFailed     StepState = "Failed"
	StateSkipped    StepState = "Skipped"
	StateCancelled  StepState = "Cancelled"
	StateRolledBack StepState = "RolledBack"
)

var ErrInvalidTransition = errors.New("invalid state transition")

// StateMachine manages execution state transitions securely.
type StateMachine struct {
	current StepState
}

func NewStateMachine() *StateMachine {
	return &StateMachine{current: StatePending}
}

func (s *StateMachine) Current() StepState {
	return s.current
}

func (s *StateMachine) Transition(next StepState) error {
	switch s.current {
	case StatePending:
		if next != StateReady && next != StateSkipped && next != StateCancelled {
			return ErrInvalidTransition
		}
	case StateReady:
		if next != StateRunning && next != StateCancelled {
			return ErrInvalidTransition
		}
	case StateRunning:
		if next != StateSucceeded && next != StateFailed && next != StateCancelled {
			return ErrInvalidTransition
		}
	case StateFailed:
		if next != StateRolledBack && next != StateReady {
			return ErrInvalidTransition
		}
	case StateSucceeded:
		if next != StateRolledBack {
			return ErrInvalidTransition
		}
	case StateSkipped, StateCancelled, StateRolledBack:
		return ErrInvalidTransition
	default:
		return ErrInvalidTransition
	}
	s.current = next
	return nil
}
