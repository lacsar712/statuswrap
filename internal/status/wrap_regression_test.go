package status_test

import (
	"testing"

	"example.com/statuswrap/internal/service"
	"example.com/statuswrap/internal/status"
)

// TestRegressionWrapKeepsIsNotFound ensures that wrapping ErrNotFound with an
// operation name prefix does not break errors.Is detection: IsNotFound must
// still report true after Wrap.
func TestRegressionWrapKeepsIsNotFound(t *testing.T) {
	t.Parallel()

	err := status.Wrap("某操作", status.ErrNotFound)
	if err == nil {
		t.Fatal("expected non-nil error from Wrap")
	}
	if !status.IsNotFound(err) {
		t.Fatalf("IsNotFound=false after Wrap; want true (err=%v)", err)
	}
}

// TestRegressionLoadMissingStillNotFound covers the business LoadMissing path:
// a resource/session lookup that returns ErrNotFound must stay recognisable as
// not-found after being wrapped with an operation name.
func TestRegressionLoadMissingStillNotFound(t *testing.T) {
	t.Parallel()

	err := service.LoadMissing("session-123")
	if !status.IsNotFound(err) {
		t.Fatalf("IsNotFound=false for LoadMissing; want true (err=%v)", err)
	}
}
