package executor

import (
	"context"
	"errors"
	"time"
)

type RetryStrategy interface {
	NextBackoff(attempt int) (time.Duration, bool)
}

type NoRetry struct{}

func (n *NoRetry) NextBackoff(attempt int) (time.Duration, bool) {
	return 0, false
}

type FixedRetry struct {
	MaxAttempts int
	Interval    time.Duration
}

func (f *FixedRetry) NextBackoff(attempt int) (time.Duration, bool) {
	if attempt >= f.MaxAttempts {
		return 0, false
	}
	return f.Interval, true
}

type ExponentialRetry struct {
	MaxAttempts int
	Initial     time.Duration
	Multiplier  float64
}

func (e *ExponentialRetry) NextBackoff(attempt int) (time.Duration, bool) {
	if attempt >= e.MaxAttempts {
		return 0, false
	}
	dur := float64(e.Initial)
	for i := 1; i < attempt; i++ {
		dur *= e.Multiplier
	}
	return time.Duration(dur), true
}

func SleepWithContext(ctx context.Context, d time.Duration) error {
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

type NonRetryableError struct {
	Err error
}

func (n *NonRetryableError) Error() string { return n.Err.Error() }
func (n *NonRetryableError) Unwrap() error { return n.Err }

func IsRetryable(err error) bool {
	var nonRetry *NonRetryableError
	return !errors.As(err, &nonRetry)
}
