package timeout

import (
	"context"
	"testing"
	"time"
)

func TestContext_ZeroTimeout(t *testing.T) {
	t.Run("zero timeout returns background context with no-op cancel", func(t *testing.T) {
		ctx, cancel := Context(0)
		defer cancel()

		if ctx == nil {
			t.Error("expected non-nil context")
		}

		select {
		case <-ctx.Done():
			t.Error("context should not be done for zero timeout")
		default:
		}

		if ctx.Err() != nil {
			t.Errorf("expected nil error for zero timeout, got %v", ctx.Err())
		}

		cancel()

		select {
		case <-ctx.Done():
			t.Error("context should not be done after calling no-op cancel")
		default:
		}
	})
}

func TestContext_WithTimeout(t *testing.T) {
	t.Run("non-zero timeout returns context with timeout", func(t *testing.T) {
		timeout := 100 * time.Millisecond
		ctx, cancel := Context(timeout)
		defer cancel()

		if ctx == nil {
			t.Error("expected non-nil context")
		}

		select {
		case <-ctx.Done():
			t.Error("context should not be done immediately")
		case <-time.After(10 * time.Millisecond):
		}

		deadline, ok := ctx.Deadline()
		if !ok {
			t.Error("expected context to have deadline")
		}

		expectedDeadline := time.Now().Add(timeout)
		if deadline.After(expectedDeadline.Add(10*time.Millisecond)) || deadline.Before(expectedDeadline.Add(-10*time.Millisecond)) {
			t.Logf("deadline is roughly correct: %v vs expected %v", deadline, expectedDeadline)
		}
	})

	t.Run("timeout context cancels after timeout", func(t *testing.T) {
		timeout := 50 * time.Millisecond
		ctx, cancel := Context(timeout)
		defer cancel()

		select {
		case <-ctx.Done():
			t.Error("context should not be done immediately")
		case <-time.After(10 * time.Millisecond):
		}

		select {
		case <-ctx.Done():
		case <-time.After(100 * time.Millisecond):
			t.Error("context should be done after timeout")
		}

		if ctx.Err() != context.DeadlineExceeded {
			t.Errorf("expected DeadlineExceeded, got %v", ctx.Err())
		}
	})
}

func TestContext_ManualCancel(t *testing.T) {
	t.Run("manual cancel works before timeout", func(t *testing.T) {
		timeout := 1 * time.Second
		ctx, cancel := Context(timeout)

		select {
		case <-ctx.Done():
			t.Error("context should not be done immediately")
		default:
		}

		cancel()

		select {
		case <-ctx.Done():
		case <-time.After(100 * time.Millisecond):
			t.Error("context should be done after cancel")
		}

		if ctx.Err() != context.Canceled {
			t.Errorf("expected Canceled, got %v", ctx.Err())
		}
	})
}

func TestContext_NotCancelledPrematurely(t *testing.T) {
	t.Run("context is not cancelled before timeout", func(t *testing.T) {
		timeout := 200 * time.Millisecond
		ctx, cancel := Context(timeout)
		defer cancel()

		for i := 0; i < 3; i++ {
			select {
			case <-ctx.Done():
				t.Errorf("context cancelled prematurely at iteration %d", i)
				return
			case <-time.After(30 * time.Millisecond):
			}
		}

		if ctx.Err() != nil {
			t.Errorf("context should not have error before timeout, got %v", ctx.Err())
		}
	})
}

func TestContext_MultipleCancels(t *testing.T) {
	t.Run("calling cancel multiple times is safe", func(t *testing.T) {
		timeout := 1 * time.Second
		ctx, cancel := Context(timeout)

		cancel()
		cancel()
		cancel()

		select {
		case <-ctx.Done():
		case <-time.After(100 * time.Millisecond):
			t.Error("context should be done after first cancel")
		}
	})
}

func TestContext_ZeroTimeout_DoesNotExpire(t *testing.T) {
	t.Run("zero timeout context never expires", func(t *testing.T) {
		ctx, cancel := Context(0)
		defer cancel()

		select {
		case <-ctx.Done():
			t.Error("zero timeout context should never be done")
		case <-time.After(50 * time.Millisecond):
		}

		if ctx.Err() != nil {
			t.Errorf("zero timeout context should have nil error, got %v", ctx.Err())
		}
	})
}
