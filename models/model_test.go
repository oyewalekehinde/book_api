package model

import (
	"encoding/json"
	"testing"
)

func TestBook_JSONMarshal(t *testing.T) {
	book := Book{
		ID:            "507f1f77bcf86cd799439011",
		Title:         "Go Programming",
		Author:        "John Doe",
		NoOfChapters:  12,
		PublishedDate: "2023-01-15",
	}

	data, err := json.Marshal(book)
	if err != nil {
		t.Fatalf("failed to marshal book: %v", err)
	}

	var result map[string]interface{}
	if err := json.Unmarshal(data, &result); err != nil {
		t.Fatalf("failed to unmarshal: %v", err)
	}

	if result["id"] != "507f1f77bcf86cd799439011" {
		t.Errorf("expected id '507f1f77bcf86cd799439011', got '%v'", result["id"])
	}
	if result["title"] != "Go Programming" {
		t.Errorf("expected title 'Go Programming', got '%v'", result["title"])
	}
	if result["author"] != "John Doe" {
		t.Errorf("expected author 'John Doe', got '%v'", result["author"])
	}
	if result["no_of_chapters"] != float64(12) {
		t.Errorf("expected no_of_chapters 12, got '%v'", result["no_of_chapters"])
	}
	if result["published_date"] != "2023-01-15" {
		t.Errorf("expected published_date '2023-01-15', got '%v'", result["published_date"])
	}
}

func TestBook_JSONUnmarshal(t *testing.T) {
	jsonStr := `{"id":"abc123","title":"Test Book","author":"Jane","no_of_chapters":5,"published_date":"2022-06-01"}`

	var book Book
	if err := json.Unmarshal([]byte(jsonStr), &book); err != nil {
		t.Fatalf("failed to unmarshal: %v", err)
	}

	if book.ID != "abc123" {
		t.Errorf("expected ID 'abc123', got '%s'", book.ID)
	}
	if book.Title != "Test Book" {
		t.Errorf("expected Title 'Test Book', got '%s'", book.Title)
	}
	if book.Author != "Jane" {
		t.Errorf("expected Author 'Jane', got '%s'", book.Author)
	}
	if book.NoOfChapters != 5 {
		t.Errorf("expected NoOfChapters 5, got %d", book.NoOfChapters)
	}
	if book.PublishedDate != "2022-06-01" {
		t.Errorf("expected PublishedDate '2022-06-01', got '%s'", book.PublishedDate)
	}
}

func TestBook_OmitEmpty(t *testing.T) {
	book := Book{
		Title: "Only Title",
	}

	data, err := json.Marshal(book)
	if err != nil {
		t.Fatalf("failed to marshal: %v", err)
	}

	var result map[string]interface{}
	if err := json.Unmarshal(data, &result); err != nil {
		t.Fatalf("failed to unmarshal: %v", err)
	}

	if _, exists := result["id"]; exists {
		t.Error("expected 'id' to be omitted when empty")
	}
	if _, exists := result["author"]; exists {
		t.Error("expected 'author' to be omitted when empty")
	}
	if _, exists := result["no_of_chapters"]; exists {
		t.Error("expected 'no_of_chapters' to be omitted when zero")
	}
	if _, exists := result["published_date"]; exists {
		t.Error("expected 'published_date' to be omitted when empty")
	}
	if result["title"] != "Only Title" {
		t.Errorf("expected title 'Only Title', got '%v'", result["title"])
	}
}

func TestCustomResponse_JSONMarshal(t *testing.T) {
	resp := CustomResponse{
		Status:  true,
		Message: "Success",
		Data:    map[string]string{"key": "value"},
	}

	data, err := json.Marshal(resp)
	if err != nil {
		t.Fatalf("failed to marshal: %v", err)
	}

	var result map[string]interface{}
	if err := json.Unmarshal(data, &result); err != nil {
		t.Fatalf("failed to unmarshal: %v", err)
	}

	if result["status"] != true {
		t.Errorf("expected status true, got %v", result["status"])
	}
	if result["message"] != "Success" {
		t.Errorf("expected message 'Success', got '%v'", result["message"])
	}
	if result["data"] == nil {
		t.Error("expected data to not be nil")
	}
}

func TestCustomResponse_ErrorResponse(t *testing.T) {
	resp := CustomResponse{
		Status:  false,
		Message: "Something went wrong",
		Data:    nil,
	}

	data, err := json.Marshal(resp)
	if err != nil {
		t.Fatalf("failed to marshal: %v", err)
	}

	var result CustomResponse
	if err := json.Unmarshal(data, &result); err != nil {
		t.Fatalf("failed to unmarshal: %v", err)
	}

	if result.Status {
		t.Error("expected status to be false")
	}
	if result.Message != "Something went wrong" {
		t.Errorf("expected message 'Something went wrong', got '%s'", result.Message)
	}
	if result.Data != nil {
		t.Error("expected data to be nil")
	}
}

func TestCustomResponse_WithSliceData(t *testing.T) {
	books := []Book{
		{Title: "Book 1", Author: "Author 1"},
		{Title: "Book 2", Author: "Author 2"},
	}
	resp := CustomResponse{
		Status:  true,
		Message: "Books fetched",
		Data:    books,
	}

	data, err := json.Marshal(resp)
	if err != nil {
		t.Fatalf("failed to marshal: %v", err)
	}

	var result map[string]interface{}
	if err := json.Unmarshal(data, &result); err != nil {
		t.Fatalf("failed to unmarshal: %v", err)
	}

	dataSlice, ok := result["data"].([]interface{})
	if !ok {
		t.Fatal("expected data to be a slice")
	}
	if len(dataSlice) != 2 {
		t.Errorf("expected 2 items in data, got %d", len(dataSlice))
	}
}
