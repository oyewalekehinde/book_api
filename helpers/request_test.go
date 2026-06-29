package helpers

import (
	"bytes"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gorilla/mux"
)

// errReader is a reader that always returns an error.
type errReader struct{}

func (errReader) Read(p []byte) (int, error) {
	return 0, errors.New("read error")
}

func TestDecodeRequestBody_Success(t *testing.T) {
	body := bytes.NewBufferString(`{"title":"Test Book","author":"Author"}`)
	req := httptest.NewRequest(http.MethodPost, "/", body)

	var result struct {
		Title  string `json:"title"`
		Author string `json:"author"`
	}

	err := DecodeRequestBody(req, &result)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if result.Title != "Test Book" {
		t.Errorf("expected title 'Test Book', got '%s'", result.Title)
	}
	if result.Author != "Author" {
		t.Errorf("expected author 'Author', got '%s'", result.Author)
	}
}

func TestDecodeRequestBody_InvalidJSON(t *testing.T) {
	body := bytes.NewBufferString(`{invalid json}`)
	req := httptest.NewRequest(http.MethodPost, "/", body)

	var result struct {
		Title string `json:"title"`
	}

	err := DecodeRequestBody(req, &result)
	if err == nil {
		t.Fatal("expected error for invalid JSON, got nil")
	}
}

func TestDecodeRequestBody_EmptyBody(t *testing.T) {
	body := bytes.NewBufferString(``)
	req := httptest.NewRequest(http.MethodPost, "/", body)

	var result struct {
		Title string `json:"title"`
	}

	err := DecodeRequestBody(req, &result)
	if err == nil {
		t.Fatal("expected error for empty body, got nil")
	}
}

func TestParseObjectID_ValidHex(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/book/507f1f77bcf86cd799439011", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "507f1f77bcf86cd799439011"})

	id, err := ParseObjectID(req, "id")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if id.Hex() != "507f1f77bcf86cd799439011" {
		t.Errorf("expected '507f1f77bcf86cd799439011', got '%s'", id.Hex())
	}
}

func TestParseObjectID_InvalidHex(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/book/invalid", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "invalid"})

	_, err := ParseObjectID(req, "id")
	if err == nil {
		t.Fatal("expected error for invalid hex, got nil")
	}
}

func TestParseObjectID_MissingKey(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/book/", nil)
	req = mux.SetURLVars(req, map[string]string{})

	_, err := ParseObjectID(req, "id")
	if err == nil {
		t.Fatal("expected error for missing key, got nil")
	}
}

func TestDecodeRequestBody_ReadError(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/", nil)
	req.Body = io.NopCloser(errReader{})

	var result struct {
		Title string `json:"title"`
	}

	err := DecodeRequestBody(req, &result)
	if err == nil {
		t.Fatal("expected error for read failure, got nil")
	}
}
