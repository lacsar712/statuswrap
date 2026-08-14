package status_test

import (
	"testing"

	"example.com/statuswrap/internal/status"
)

func TestWrapNil(t *testing.T) {
	if status.Wrap("op", nil) != nil {
		t.Fatal("want nil")
	}
}

func TestIsNotFoundThroughWrap(t *testing.T) {
	err := status.Wrap("load", status.ErrNotFound)
	if !status.IsNotFound(err) {
		t.Fatalf("errors.Is failed for %v", err)
	}
}
