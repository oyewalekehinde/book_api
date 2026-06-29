package handlers

import (
	model "book_api/models"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gorilla/mux"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

// mockCollection implements the Collection interface for testing.
type mockCollection struct {
	insertOneFunc func(ctx context.Context, document interface{}) (*mongo.InsertOneResult, error)
	findFunc      func(ctx context.Context, filter interface{}) (*mongo.Cursor, error)
	findOneFunc   func(ctx context.Context, filter interface{}) *mongo.SingleResult
	deleteOneFunc func(ctx context.Context, filter interface{}) (*mongo.DeleteResult, error)
	updateOneFunc func(ctx context.Context, filter interface{}, update interface{}) (*mongo.UpdateResult, error)
}

func (m *mockCollection) InsertOne(ctx context.Context, document interface{}) (*mongo.InsertOneResult, error) {
	if m.insertOneFunc != nil {
		return m.insertOneFunc(ctx, document)
	}
	return &mongo.InsertOneResult{InsertedID: primitive.NewObjectID()}, nil
}

func (m *mockCollection) Find(ctx context.Context, filter interface{}) (*mongo.Cursor, error) {
	if m.findFunc != nil {
		return m.findFunc(ctx, filter)
	}
	return mongo.NewCursorFromDocuments([]interface{}{}, nil, nil)
}

func (m *mockCollection) FindOne(ctx context.Context, filter interface{}) *mongo.SingleResult {
	if m.findOneFunc != nil {
		return m.findOneFunc(ctx, filter)
	}
	return mongo.NewSingleResultFromDocument(bson.M{}, nil, nil)
}

func (m *mockCollection) DeleteOne(ctx context.Context, filter interface{}) (*mongo.DeleteResult, error) {
	if m.deleteOneFunc != nil {
		return m.deleteOneFunc(ctx, filter)
	}
	return &mongo.DeleteResult{DeletedCount: 1}, nil
}

func (m *mockCollection) UpdateOne(ctx context.Context, filter interface{}, update interface{}) (*mongo.UpdateResult, error) {
	if m.updateOneFunc != nil {
		return m.updateOneFunc(ctx, filter, update)
	}
	return &mongo.UpdateResult{MatchedCount: 1, ModifiedCount: 1}, nil
}

func newTestHandler(mc *mockCollection) *BookHandler {
	return NewBookHandler(mc)
}

// --- CreateBook Tests ---

func TestCreateBook_Success(t *testing.T) {
	mc := &mockCollection{
		insertOneFunc: func(ctx context.Context, document interface{}) (*mongo.InsertOneResult, error) {
			return &mongo.InsertOneResult{InsertedID: primitive.NewObjectID()}, nil
		},
	}
	h := newTestHandler(mc)

	body := `{"title":"Test Book","author":"Test Author","no_of_chapters":10}`
	req := httptest.NewRequest(http.MethodPost, "/book", bytes.NewBufferString(body))
	w := httptest.NewRecorder()

	h.CreateBook(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, w.Code)
	}

	var resp model.CustomResponse
	json.NewDecoder(w.Body).Decode(&resp)
	if !resp.Status {
		t.Error("expected status true")
	}
	if resp.Message != "Book Successfully Created" {
		t.Errorf("expected 'Book Successfully Created', got '%s'", resp.Message)
	}
}

func TestCreateBook_InvalidBody(t *testing.T) {
	mc := &mockCollection{}
	h := newTestHandler(mc)

	req := httptest.NewRequest(http.MethodPost, "/book", bytes.NewBufferString(`{invalid`))
	w := httptest.NewRecorder()

	h.CreateBook(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected status %d, got %d", http.StatusBadRequest, w.Code)
	}

	var resp model.CustomResponse
	json.NewDecoder(w.Body).Decode(&resp)
	if resp.Status {
		t.Error("expected status false")
	}
}

func TestCreateBook_DBError(t *testing.T) {
	mc := &mockCollection{
		insertOneFunc: func(ctx context.Context, document interface{}) (*mongo.InsertOneResult, error) {
			return nil, errors.New("db connection error")
		},
	}
	h := newTestHandler(mc)

	body := `{"title":"Test Book","author":"Test Author"}`
	req := httptest.NewRequest(http.MethodPost, "/book", bytes.NewBufferString(body))
	w := httptest.NewRecorder()

	h.CreateBook(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("expected status %d, got %d", http.StatusInternalServerError, w.Code)
	}
}

func TestCreateBook_EmptyBody(t *testing.T) {
	mc := &mockCollection{}
	h := newTestHandler(mc)

	req := httptest.NewRequest(http.MethodPost, "/book", bytes.NewBufferString(``))
	w := httptest.NewRecorder()

	h.CreateBook(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected status %d, got %d", http.StatusBadRequest, w.Code)
	}
}

// --- GetBooks Tests ---

func TestGetBooks_Empty(t *testing.T) {
	mc := &mockCollection{
		findFunc: func(ctx context.Context, filter interface{}) (*mongo.Cursor, error) {
			return mongo.NewCursorFromDocuments([]interface{}{}, nil, nil)
		},
	}
	h := newTestHandler(mc)

	req := httptest.NewRequest(http.MethodGet, "/books", nil)
	w := httptest.NewRecorder()

	h.GetBooks(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, w.Code)
	}

	var resp model.CustomResponse
	json.NewDecoder(w.Body).Decode(&resp)
	if !resp.Status {
		t.Error("expected status true")
	}
	if resp.Message != "Books fetched successfully" {
		t.Errorf("expected 'Books fetched successfully', got '%s'", resp.Message)
	}
}

func TestGetBooks_WithBooks(t *testing.T) {
	book1 := bson.M{"title": "Book 1", "author": "Author 1"}
	book2 := bson.M{"title": "Book 2", "author": "Author 2"}
	mc := &mockCollection{
		findFunc: func(ctx context.Context, filter interface{}) (*mongo.Cursor, error) {
			return mongo.NewCursorFromDocuments([]interface{}{book1, book2}, nil, nil)
		},
	}
	h := newTestHandler(mc)

	req := httptest.NewRequest(http.MethodGet, "/books", nil)
	w := httptest.NewRecorder()

	h.GetBooks(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, w.Code)
	}

	var resp model.CustomResponse
	json.NewDecoder(w.Body).Decode(&resp)
	if !resp.Status {
		t.Error("expected status true")
	}
}

func TestGetBooks_DecodeError(t *testing.T) {
	// Create a document that will fail to decode into model.Book
	// A BSON document with an incompatible type for a known field triggers decode error
	badDoc := bson.M{"no_of_chapters": "not_a_number"} // string instead of int
	mc := &mockCollection{
		findFunc: func(ctx context.Context, filter interface{}) (*mongo.Cursor, error) {
			return mongo.NewCursorFromDocuments([]interface{}{badDoc}, nil, nil)
		},
	}
	h := newTestHandler(mc)

	req := httptest.NewRequest(http.MethodGet, "/books", nil)
	w := httptest.NewRecorder()

	h.GetBooks(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("expected status %d, got %d", http.StatusInternalServerError, w.Code)
	}
}

func TestGetBooks_DBError(t *testing.T) {
	mc := &mockCollection{
		findFunc: func(ctx context.Context, filter interface{}) (*mongo.Cursor, error) {
			return nil, errors.New("db error")
		},
	}
	h := newTestHandler(mc)

	req := httptest.NewRequest(http.MethodGet, "/books", nil)
	w := httptest.NewRecorder()

	h.GetBooks(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("expected status %d, got %d", http.StatusInternalServerError, w.Code)
	}
}

// --- GetBook Tests ---

func TestGetBook_InvalidID(t *testing.T) {
	mc := &mockCollection{}
	h := newTestHandler(mc)

	req := httptest.NewRequest(http.MethodGet, "/book/invalid", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "invalid"})
	w := httptest.NewRecorder()

	h.GetBook(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected status %d, got %d", http.StatusBadRequest, w.Code)
	}

	var resp model.CustomResponse
	json.NewDecoder(w.Body).Decode(&resp)
	if resp.Status {
		t.Error("expected status false")
	}
	if resp.Message != "Invalid book ID" {
		t.Errorf("expected 'Invalid book ID', got '%s'", resp.Message)
	}
}

func TestGetBook_NotFound(t *testing.T) {
	mc := &mockCollection{
		findOneFunc: func(ctx context.Context, filter interface{}) *mongo.SingleResult {
			return mongo.NewSingleResultFromDocument(nil, mongo.ErrNoDocuments, nil)
		},
	}
	h := newTestHandler(mc)

	validID := primitive.NewObjectID().Hex()
	req := httptest.NewRequest(http.MethodGet, "/book/"+validID, nil)
	req = mux.SetURLVars(req, map[string]string{"id": validID})
	w := httptest.NewRecorder()

	h.GetBook(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("expected status %d, got %d", http.StatusNotFound, w.Code)
	}
}

func TestGetBook_Success(t *testing.T) {
	testBook := bson.M{
		"title":  "Found Book",
		"author": "Known Author",
	}
	mc := &mockCollection{
		findOneFunc: func(ctx context.Context, filter interface{}) *mongo.SingleResult {
			return mongo.NewSingleResultFromDocument(testBook, nil, nil)
		},
	}
	h := newTestHandler(mc)

	validID := primitive.NewObjectID().Hex()
	req := httptest.NewRequest(http.MethodGet, "/book/"+validID, nil)
	req = mux.SetURLVars(req, map[string]string{"id": validID})
	w := httptest.NewRecorder()

	h.GetBook(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, w.Code)
	}

	var resp model.CustomResponse
	json.NewDecoder(w.Body).Decode(&resp)
	if !resp.Status {
		t.Error("expected status true")
	}
	if resp.Message != "Book fetched successfully" {
		t.Errorf("expected 'Book fetched successfully', got '%s'", resp.Message)
	}
}

// --- DeleteBook Tests ---

func TestDeleteBook_InvalidID(t *testing.T) {
	mc := &mockCollection{}
	h := newTestHandler(mc)

	req := httptest.NewRequest(http.MethodDelete, "/book/badid", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "badid"})
	w := httptest.NewRecorder()

	h.DeleteBook(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected status %d, got %d", http.StatusBadRequest, w.Code)
	}
}

func TestDeleteBook_Success(t *testing.T) {
	mc := &mockCollection{
		deleteOneFunc: func(ctx context.Context, filter interface{}) (*mongo.DeleteResult, error) {
			return &mongo.DeleteResult{DeletedCount: 1}, nil
		},
	}
	h := newTestHandler(mc)

	validID := primitive.NewObjectID().Hex()
	req := httptest.NewRequest(http.MethodDelete, "/book/"+validID, nil)
	req = mux.SetURLVars(req, map[string]string{"id": validID})
	w := httptest.NewRecorder()

	h.DeleteBook(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, w.Code)
	}

	var resp model.CustomResponse
	json.NewDecoder(w.Body).Decode(&resp)
	if !resp.Status {
		t.Error("expected status true")
	}
	if resp.Message != "Book deleted successfully" {
		t.Errorf("expected 'Book deleted successfully', got '%s'", resp.Message)
	}
}

func TestDeleteBook_NotFound(t *testing.T) {
	mc := &mockCollection{
		deleteOneFunc: func(ctx context.Context, filter interface{}) (*mongo.DeleteResult, error) {
			return &mongo.DeleteResult{DeletedCount: 0}, nil
		},
	}
	h := newTestHandler(mc)

	validID := primitive.NewObjectID().Hex()
	req := httptest.NewRequest(http.MethodDelete, "/book/"+validID, nil)
	req = mux.SetURLVars(req, map[string]string{"id": validID})
	w := httptest.NewRecorder()

	h.DeleteBook(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("expected status %d, got %d", http.StatusNotFound, w.Code)
	}
}

func TestDeleteBook_DBError(t *testing.T) {
	mc := &mockCollection{
		deleteOneFunc: func(ctx context.Context, filter interface{}) (*mongo.DeleteResult, error) {
			return nil, errors.New("db error")
		},
	}
	h := newTestHandler(mc)

	validID := primitive.NewObjectID().Hex()
	req := httptest.NewRequest(http.MethodDelete, "/book/"+validID, nil)
	req = mux.SetURLVars(req, map[string]string{"id": validID})
	w := httptest.NewRecorder()

	h.DeleteBook(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("expected status %d, got %d", http.StatusInternalServerError, w.Code)
	}
}

// --- UpdateBook Tests ---

func TestUpdateBook_InvalidID(t *testing.T) {
	mc := &mockCollection{}
	h := newTestHandler(mc)

	body := `{"title":"Updated"}`
	req := httptest.NewRequest(http.MethodPatch, "/book/invalid", bytes.NewBufferString(body))
	req = mux.SetURLVars(req, map[string]string{"id": "invalid"})
	w := httptest.NewRecorder()

	h.UpdateBook(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected status %d, got %d", http.StatusBadRequest, w.Code)
	}
}

func TestUpdateBook_InvalidBody(t *testing.T) {
	mc := &mockCollection{}
	h := newTestHandler(mc)

	validID := primitive.NewObjectID().Hex()
	req := httptest.NewRequest(http.MethodPatch, "/book/"+validID, bytes.NewBufferString(`{bad`))
	req = mux.SetURLVars(req, map[string]string{"id": validID})
	w := httptest.NewRecorder()

	h.UpdateBook(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected status %d, got %d", http.StatusBadRequest, w.Code)
	}
}

func TestUpdateBook_Success(t *testing.T) {
	mc := &mockCollection{
		updateOneFunc: func(ctx context.Context, filter interface{}, update interface{}) (*mongo.UpdateResult, error) {
			return &mongo.UpdateResult{MatchedCount: 1, ModifiedCount: 1}, nil
		},
	}
	h := newTestHandler(mc)

	validID := primitive.NewObjectID().Hex()
	body := `{"title":"Updated Title","author":"New Author"}`
	req := httptest.NewRequest(http.MethodPatch, "/book/"+validID, bytes.NewBufferString(body))
	req = mux.SetURLVars(req, map[string]string{"id": validID})
	w := httptest.NewRecorder()

	h.UpdateBook(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, w.Code)
	}

	var resp model.CustomResponse
	json.NewDecoder(w.Body).Decode(&resp)
	if !resp.Status {
		t.Error("expected status true")
	}
	if resp.Message != "Book updated successfully" {
		t.Errorf("expected 'Book updated successfully', got '%s'", resp.Message)
	}
}

func TestUpdateBook_DBError(t *testing.T) {
	mc := &mockCollection{
		updateOneFunc: func(ctx context.Context, filter interface{}, update interface{}) (*mongo.UpdateResult, error) {
			return nil, errors.New("db error")
		},
	}
	h := newTestHandler(mc)

	validID := primitive.NewObjectID().Hex()
	body := `{"title":"Updated Title"}`
	req := httptest.NewRequest(http.MethodPatch, "/book/"+validID, bytes.NewBufferString(body))
	req = mux.SetURLVars(req, map[string]string{"id": validID})
	w := httptest.NewRecorder()

	h.UpdateBook(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("expected status %d, got %d", http.StatusInternalServerError, w.Code)
	}
}

// --- NewBookHandler Tests ---

func TestNewBookHandler(t *testing.T) {
	mc := &mockCollection{}
	h := NewBookHandler(mc)
	if h == nil {
		t.Fatal("expected non-nil handler")
	}
	if h.Collection == nil {
		t.Fatal("expected non-nil collection")
	}
}
