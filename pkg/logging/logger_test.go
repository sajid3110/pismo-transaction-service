package logging

import (
	"testing"

	"go.uber.org/zap"
)

func TestNew_Production(t *testing.T) {
	log, err := New("info", false)
	if err != nil {
		t.Fatal(err)
	}
	if log == nil {
		t.Fatal("expected logger")
	}
	_ = log.Sync()
}

func TestNew_Development(t *testing.T) {
	log, err := New("debug", true)
	if err != nil {
		t.Fatal(err)
	}
	log.Info("test", zap.String("k", "v"))
	_ = log.Sync()
}

func TestNew_InvalidLevel(t *testing.T) {
	_, err := New("not-a-level", false)
	if err == nil {
		t.Fatal("expected error")
	}
}
