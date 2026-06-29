package helpers

import (
	model "book_api/models"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestSendJSON(t *testing.T) {
	w := httptest.NewRecorder()
	payload := map[string]string{"key": "value"}

	SendJSON(w, http.StatusOK, payload)

	if w.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, w.Code)
	}
	if ct := w.Header().Get("Content-Type"); ct != "application/json" {
		t.Errorf("expected Content-Type 'application/json', got '%s'", ct)
	}

	var result map[string]string
	if err := json.NewDecoder(w.Body).Decode(&result); err != nil {
		t.Fatalf("failed to decode response body: %v", err)
	}
	if result["key"] != "value" {
		t.Errorf("expected key='value', got key='%s'", result["key"])
	}
}

func TestSendJSON_DifferentStatusCodes(t *testing.T) {
	tests := []struct {
		name       string
		statusCode int
	}{
		{"OK", http.StatusOK},
		{"Created", http.StatusCreated},
		{"BadRequest", http.StatusBadRequest},
		{"NotFound", http.StatusNotFound},
		{"InternalServerError", http.StatusInternalServerError},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			SendJSON(w, tt.statusCode, nil)
			if w.Code != tt.statusCode {
				t.Errorf("expected status %d, got %d", tt.statusCode, w.Code)
			}
		})
	}
}

func TestSendSuccess(t *testing.T) {
	w := httptest.NewRecorder()
	data := map[string]string{"id": "123"}

	SendSuccess(w, "Operation successful", data)

	if w.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, w.Code)
	}

	var result model.CustomResponse
	if err := json.NewDecoder(w.Body).Decode(&result); err != nil {
		t.Fatalf("failed to decode response body: %v", err)
	}
	if !result.Status {
		t.Error("expected Status to be true")
	}
	if result.Message != "Operation successful" {
		t.Errorf("expected message 'Operation successful', got '%s'", result.Message)
	}
	if result.Data == nil {
		t.Error("expected Data to not be nil")
	}
}

func TestSendSuccess_NilData(t *testing.T) {
	w := httptest.NewRecorder()

	SendSuccess(w, "Done", nil)

	var result model.CustomResponse
	if err := json.NewDecoder(w.Body).Decode(&result); err != nil {
		t.Fatalf("failed to decode response body: %v", err)
	}
	if !result.Status {
		t.Error("expected Status to be true")
	}
	if result.Message != "Done" {
		t.Errorf("expected message 'Done', got '%s'", result.Message)
	}
}

func TestSendError(t *testing.T) {
	w := httptest.NewRecorder()

	SendError(w, http.StatusBadRequest, "Invalid input")

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected status %d, got %d", http.StatusBadRequest, w.Code)
	}

	var result model.CustomResponse
	if err := json.NewDecoder(w.Body).Decode(&result); err != nil {
		t.Fatalf("failed to decode response body: %v", err)
	}
	if result.Status {
		t.Error("expected Status to be false")
	}
	if result.Message != "Invalid input" {
		t.Errorf("expected message 'Invalid input', got '%s'", result.Message)
	}
}

func TestSendError_NotFound(t *testing.T) {
	w := httptest.NewRecorder()

	SendError(w, http.StatusNotFound, "Not found")

	if w.Code != http.StatusNotFound {
		t.Errorf("expected status %d, got %d", http.StatusNotFound, w.Code)
	}

	var result model.CustomResponse
	if err := json.NewDecoder(w.Body).Decode(&result); err != nil {
		t.Fatalf("failed to decode response body: %v", err)
	}
	if result.Status {
		t.Error("expected Status to be false")
	}
	if result.Message != "Not found" {
		t.Errorf("expected message 'Not found', got '%s'", result.Message)
	}
}
