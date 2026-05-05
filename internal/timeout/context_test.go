package timeout

import (
	"context"
	"testing"
	"time"
)

func TestContext_NoTimeout(t *testing.T) {
	ctx, cancel := Context(0)
	defer cancel()

	if ctx == nil {
		t.Error("Context(0) returned nil context")
	}

	if ctx.Err() != nil {
		t.Errorf("Context(0) should not have an error initially, got: %v", ctx.Err())
	}

	select {
	case <-ctx.Done():
		t.Error("Context(0) should not be done immediately")
	case <-time.After(10 * time.Millisecond):
	}

	if ctx != context.Background() {
		t.Error("Context(0) should return context.Background()")
	}

	_, ok := ctx.Deadline()
	if ok {
		t.Error("Context(0) should not have a deadline")
	}
}

func TestContext_WithTimeout(t *testing.T) {
	shortTimeout := 50 * time.Millisecond
	ctx, cancel := Context(shortTimeout)
	defer cancel()

	if ctx == nil {
		t.Error("Context(timeout) returned nil context")
	}

	deadline, ok := ctx.Deadline()
	if !ok {
		t.Error("Context(timeout) should have a deadline")
	}

	expectedDeadline := time.Now().Add(shortTimeout)
	if deadline.After(expectedDeadline.Add(10*time.Millisecond)) || deadline.Before(expectedDeadline.Add(-10*time.Millisecond)) {
		t.Errorf("Deadline not within expected range")
	}

	select {
	case <-ctx.Done():
		if ctx.Err() != context.DeadlineExceeded {
			t.Errorf("After timeout, ctx.Err() = %v, want %v", ctx.Err(), context.DeadlineExceeded)
		}
	case <-time.After(100 * time.Millisecond):
		t.Error("Context should have timed out after 50ms")
	}
}

func TestContext_CancelBeforeTimeout(t *testing.T) {
	longTimeout := 1 * time.Second
	ctx, cancel := Context(longTimeout)

	cancel()

	select {
	case <-ctx.Done():
		if ctx.Err() != context.Canceled {
			t.Errorf("After cancel(), ctx.Err() = %v, want %v", ctx.Err(), context.Canceled)
		}
	case <-time.After(50 * time.Millisecond):
		t.Error("Context should have been canceled immediately")
	}
}
