package handlers

import (
	"book_api/helpers"
	model "book_api/models"
	"context"
	"net/http"

	"go.mongodb.org/mongo-driver/bson"

	"go.mongodb.org/mongo-driver/mongo"
)

// Collection defines the interface for MongoDB collection operations used by handlers.
type Collection interface {
	InsertOne(ctx context.Context, document interface{}) (*mongo.InsertOneResult, error)
	Find(ctx context.Context, filter interface{}) (*mongo.Cursor, error)
	FindOne(ctx context.Context, filter interface{}) *mongo.SingleResult
	DeleteOne(ctx context.Context, filter interface{}) (*mongo.DeleteResult, error)
	UpdateOne(ctx context.Context, filter interface{}, update interface{}) (*mongo.UpdateResult, error)
}

// BookHandler contains the dependencies for book HTTP handlers.
type BookHandler struct {
	Collection Collection
}

// NewBookHandler creates a new BookHandler with the given collection.
func NewBookHandler(c Collection) *BookHandler {
	return &BookHandler{Collection: c}
}

// CreateBook handles POST /book requests.
func (h *BookHandler) CreateBook(w http.ResponseWriter, r *http.Request) {
	var book model.Book
	if err := helpers.DecodeRequestBody(r, &book); err != nil {
		helpers.SendError(w, http.StatusBadRequest, "Something went wrong")
		return
	}

	_, err := h.Collection.InsertOne(context.TODO(), book)
	if err != nil {
		helpers.SendError(w, http.StatusInternalServerError, "Failed to create book")
		return
	}
	helpers.SendSuccess(w, "Book Successfully Created", nil)
}

// GetBooks handles GET /books requests.
func (h *BookHandler) GetBooks(w http.ResponseWriter, r *http.Request) {
	var books []model.Book

	cursor, err := h.Collection.Find(context.TODO(), bson.M{})
	if err != nil {
		helpers.SendError(w, http.StatusInternalServerError, "Database Error")
		return
	}
	defer cursor.Close(context.TODO())

	for cursor.Next(context.TODO()) {
		var book model.Book
		if err := cursor.Decode(&book); err != nil {
			helpers.SendError(w, http.StatusInternalServerError, "Decode Error")
			return
		}
		books = append(books, book)
	}
	helpers.SendSuccess(w, "Books fetched successfully", books)
}

// GetBook handles GET /book/{id} requests.
func (h *BookHandler) GetBook(w http.ResponseWriter, r *http.Request) {
	id, err := helpers.ParseObjectID(r, "id")
	if err != nil {
		helpers.SendError(w, http.StatusBadRequest, "Invalid book ID")
		return
	}

	var book model.Book
	if err := h.Collection.FindOne(context.TODO(), bson.M{"_id": id}).Decode(&book); err != nil {
		helpers.SendError(w, http.StatusNotFound, "Book Not Found")
		return
	}

	helpers.SendSuccess(w, "Book fetched successfully", book)
}

// DeleteBook handles DELETE /book/{id} requests.
func (h *BookHandler) DeleteBook(w http.ResponseWriter, r *http.Request) {
	id, err := helpers.ParseObjectID(r, "id")
	if err != nil {
		helpers.SendError(w, http.StatusBadRequest, "Invalid book ID")
		return
	}

	result, err := h.Collection.DeleteOne(context.TODO(), bson.M{"_id": id})
	if err != nil {
		helpers.SendError(w, http.StatusInternalServerError, "Database Error")
		return
	}
	if result.DeletedCount == 0 {
		helpers.SendError(w, http.StatusNotFound, "Book Not Found")
		return
	}

	helpers.SendSuccess(w, "Book deleted successfully", nil)
}

// UpdateBook handles PATCH /book/{id} requests.
func (h *BookHandler) UpdateBook(w http.ResponseWriter, r *http.Request) {
	id, err := helpers.ParseObjectID(r, "id")
	if err != nil {
		helpers.SendError(w, http.StatusBadRequest, "Invalid book ID")
		return
	}

	var updateBookProps model.Book
	if err := helpers.DecodeRequestBody(r, &updateBookProps); err != nil {
		helpers.SendError(w, http.StatusBadRequest, "Something went wrong")
		return
	}

	_, err = h.Collection.UpdateOne(context.TODO(), bson.M{"_id": id}, bson.D{
		{Key: "$set", Value: updateBookProps},
	})
	if err != nil {
		helpers.SendError(w, http.StatusInternalServerError, "Failed to update book")
		return
	}
	helpers.SendSuccess(w, "Book updated successfully", nil)
}


