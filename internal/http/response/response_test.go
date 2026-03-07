package response

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/labstack/echo/v4"
)

func TestErrorEnvelopeIncludesRequestID(t *testing.T) {
	e := echo.New()
	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	c.Set("request_id", "test-req-123")

	_ = Error(c, http.StatusBadRequest, "validation error", nil)

	var envelope ErrorEnvelope
	if err := json.Unmarshal(rec.Body.Bytes(), &envelope); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}
	if envelope.RequestID != "test-req-123" {
		t.Fatalf("expected request_id 'test-req-123', got %q", envelope.RequestID)
	}
	if envelope.Success {
		t.Fatal("expected success=false")
	}
}

func TestErrorEnvelopeWithoutRequestIDOmitsField(t *testing.T) {
	e := echo.New()
	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	// no request_id set

	_ = Error(c, http.StatusInternalServerError, "internal error", nil)

	var raw map[string]interface{}
	if err := json.Unmarshal(rec.Body.Bytes(), &raw); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}
	if _, ok := raw["request_id"]; ok {
		t.Fatal("request_id should be omitted when empty")
	}
}
