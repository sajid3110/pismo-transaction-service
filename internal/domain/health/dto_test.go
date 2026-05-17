package health

import (
	"net/http"
	"testing"
)

func TestNewResponse_OK(t *testing.T) {
	resp, code := NewResponse(true)
	if code != http.StatusOK {
		t.Fatalf("code = %d", code)
	}
	if resp.Status != "ok" || resp.Database != "ok" {
		t.Fatalf("unexpected %+v", resp)
	}
}

func TestNewResponse_Degraded(t *testing.T) {
	resp, code := NewResponse(false)
	if code != http.StatusServiceUnavailable {
		t.Fatalf("code = %d", code)
	}
	if resp.Status != "degraded" || resp.Database != "unavailable" {
		t.Fatalf("unexpected %+v", resp)
	}
}
