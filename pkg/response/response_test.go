package response

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestOK(t *testing.T) {
	recorder := httptest.NewRecorder()
	OK(recorder, map[string]string{"message": "ok"})

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", recorder.Code)
	}
	if recorder.Header().Get("Content-Type") != "application/json" {
		t.Fatalf("expected application/json content-type")
	}
}

func TestCreated(t *testing.T) {
	recorder := httptest.NewRecorder()
	Created(recorder, map[string]string{"message": "created"})

	if recorder.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d", recorder.Code)
	}
}

func TestError(t *testing.T) {
	recorder := httptest.NewRecorder()
	Error(recorder, http.StatusBadRequest, "bad request")

	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", recorder.Code)
	}
	if recorder.Header().Get("Content-Type") != "application/json" {
		t.Fatalf("expected application/json content-type")
	}
	if body := recorder.Body.String(); body == "" {
		t.Fatal("expected response body")
	}
}
