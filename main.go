package main

import (
	model "book_api/models"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"

	"github.com/gorilla/mux"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

var client *mongo.Client
var bookDatabase *mongo.Database
var bookCollection *mongo.Collection

func writeErrorResponse(w http.ResponseWriter, statusCode int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	resp := model.CustomResponse{
		Status:  false,
		Message: message,
	}
	if err := json.NewEncoder(w).Encode(resp); err != nil {
		log.Printf("failed to encode error response: %v", err)
	}
}

func writeSuccessResponse(w http.ResponseWriter, message string, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	resp := model.CustomResponse{
		Status:  true,
		Message: message,
		Data:    data,
	}
	if err := json.NewEncoder(w).Encode(resp); err != nil {
		log.Printf("failed to encode success response: %v", err)
	}
}

func createBook(w http.ResponseWriter, r *http.Request) {
	reqBody, err := io.ReadAll(r.Body)
	if err != nil {
		writeErrorResponse(w, http.StatusBadRequest, "Failed to read request body")
		return
	}

	var createBook model.Book
	if err := json.Unmarshal(reqBody, &createBook); err != nil {
		writeErrorResponse(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	bookResult, err := bookCollection.InsertOne(context.TODO(), createBook)
	if err != nil {
		log.Printf("failed to insert book: %v", err)
		writeErrorResponse(w, http.StatusInternalServerError, "Failed to create book")
		return
	}
	fmt.Println(bookResult.InsertedID)
	writeSuccessResponse(w, "Book successfully created", nil)
}

func getBooks(w http.ResponseWriter, r *http.Request) {
	var books []model.Book

	data, err := bookCollection.Find(context.TODO(), bson.M{})
	if err != nil {
		log.Printf("failed to query books: %v", err)
		writeErrorResponse(w, http.StatusInternalServerError, "Failed to fetch books")
		return
	}
	defer data.Close(context.TODO())

	for data.Next(context.TODO()) {
		var book model.Book
		if err := data.Decode(&book); err != nil {
			log.Printf("failed to decode book: %v", err)
			writeErrorResponse(w, http.StatusInternalServerError, "Failed to decode book data")
			return
		}
		books = append(books, book)
	}
	if err := data.Err(); err != nil {
		log.Printf("cursor iteration error: %v", err)
		writeErrorResponse(w, http.StatusInternalServerError, "Failed to fetch books")
		return
	}

	writeSuccessResponse(w, "Books fetched successfully", books)
}

func getBook(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	idStr := vars["id"]
	id, err := primitive.ObjectIDFromHex(idStr)
	if err != nil {
		writeErrorResponse(w, http.StatusBadRequest, "Invalid book ID format")
		return
	}

	var book model.Book
	if err := bookCollection.FindOne(context.TODO(), bson.M{"_id": id}).Decode(&book); err != nil {
		if err == mongo.ErrNoDocuments {
			writeErrorResponse(w, http.StatusNotFound, "Book not found")
			return
		}
		log.Printf("failed to fetch book: %v", err)
		writeErrorResponse(w, http.StatusInternalServerError, "Failed to fetch book")
		return
	}

	writeSuccessResponse(w, "Book fetched successfully", book)
}

func deleteBook(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	idStr := vars["id"]
	id, err := primitive.ObjectIDFromHex(idStr)
	if err != nil {
		writeErrorResponse(w, http.StatusBadRequest, "Invalid book ID format")
		return
	}

	data, err := bookCollection.DeleteOne(context.TODO(), bson.M{"_id": id})
	if err != nil {
		log.Printf("failed to delete book: %v", err)
		writeErrorResponse(w, http.StatusInternalServerError, "Database error")
		return
	}
	if data.DeletedCount == 0 {
		writeErrorResponse(w, http.StatusNotFound, "Book not found")
		return
	}

	writeSuccessResponse(w, "Book deleted successfully", nil)
}

func updateBook(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	idStr := vars["id"]
	id, err := primitive.ObjectIDFromHex(idStr)
	if err != nil {
		writeErrorResponse(w, http.StatusBadRequest, "Invalid book ID format")
		return
	}

	reqBody, err := io.ReadAll(r.Body)
	if err != nil {
		writeErrorResponse(w, http.StatusBadRequest, "Failed to read request body")
		return
	}

	var updateBookProps model.Book
	if err := json.Unmarshal(reqBody, &updateBookProps); err != nil {
		writeErrorResponse(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	data, err := bookCollection.UpdateOne(context.TODO(), bson.M{"_id": id}, bson.D{
		{Key: "$set", Value: updateBookProps},
	})
	if err != nil {
		log.Printf("failed to update book: %v", err)
		writeErrorResponse(w, http.StatusInternalServerError, "Failed to update book")
		return
	}
	if data.MatchedCount == 0 {
		writeErrorResponse(w, http.StatusNotFound, "Book not found")
		return
	}

	writeSuccessResponse(w, "Book updated successfully", nil)
}

func main() {
	serverAPI := options.ServerAPI(options.ServerAPIVersion1)
	opts := options.Client().ApplyURI(os.Getenv("MONGODB")).SetServerAPIOptions(serverAPI)

	var err error
	client, err = mongo.Connect(context.TODO(), opts)
	if err != nil {
		log.Fatalf("failed to connect to MongoDB: %v", err)
	}
	defer func() {
		if err := client.Disconnect(context.TODO()); err != nil {
			log.Printf("failed to disconnect from MongoDB: %v", err)
		}
	}()

	if err := client.Database("admin").RunCommand(context.TODO(), bson.D{{Key: "ping", Value: 1}}).Err(); err != nil {
		log.Fatalf("failed to ping MongoDB: %v", err)
	}
	fmt.Println("Pinged your deployment. You successfully connected to MongoDB!")
	bookDatabase = client.Database("Book")
	bookCollection = bookDatabase.Collection("Book")

	myRoute := mux.NewRouter()

	myRoute.HandleFunc("/book", createBook).Methods("POST")
	myRoute.HandleFunc("/books", getBooks).Methods("GET")
	myRoute.HandleFunc("/book/{id}", getBook).Methods("GET")
	myRoute.HandleFunc("/book/{id}", deleteBook).Methods("DELETE")
	myRoute.HandleFunc("/book/{id}", updateBook).Methods("PATCH")

	port := os.Getenv("PORT")
	if port == "" {
		port = "3000"
	}
	fmt.Println(port)
	log.Fatal(http.ListenAndServe("0.0.0.0:"+port, myRoute))
}
