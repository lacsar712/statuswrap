package service_test

import (
	"testing"

	"example.com/statuswrap/internal/service"
	"example.com/statuswrap/internal/status"
)

func TestLoadMissing(t *testing.T) {
	err := service.LoadMissing("x")
	if !status.IsNotFound(err) {
		t.Fatalf("%v", err)
	}
}
