package main

import (
	"book_api/helpers"
	model "book_api/models"
	"context"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/gorilla/mux"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

var client *mongo.Client
var err error
var bookDatabase *mongo.Database
var bookCollection *mongo.Collection

func createBook(w http.ResponseWriter, r *http.Request) {
	var book model.Book
	if err := helpers.DecodeRequestBody(r, &book); err != nil {
		helpers.SendError(w, http.StatusBadRequest, "Something went wrong")
		return
	}

	bookResult, err := bookCollection.InsertOne(context.TODO(), book)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(bookResult.InsertedID)
	helpers.SendSuccess(w, "Book Successfully Created", nil)
}
func getBooks(w http.ResponseWriter, r *http.Request) {
	var books []model.Book

	data, err := bookCollection.Find(context.TODO(), bson.M{})
	if err != nil {
		log.Fatal(err)
	}
	defer data.Close(context.TODO())
	for data.Next(context.TODO()) {
		var book model.Book

		if err := data.Decode(&book); err != nil {
			log.Fatal(err)
		}
		books = append(books, book)
	}
	helpers.SendSuccess(w, "Books fetched successfully", books)
}
func getBook(w http.ResponseWriter, r *http.Request) {
	id, err := helpers.ParseObjectID(r, "id")
	if err != nil {
		helpers.SendError(w, http.StatusBadRequest, "Invalid book ID")
		return
	}

	var book model.Book
	if err := bookCollection.FindOne(context.TODO(), bson.M{"_id": id}).Decode(&book); err != nil {
		helpers.SendError(w, http.StatusNotFound, "Book Not Found")
		return
	}

	helpers.SendSuccess(w, "Book fetched successfully", book)
}
func deleteBook(w http.ResponseWriter, r *http.Request) {
	id, err := helpers.ParseObjectID(r, "id")
	if err != nil {
		helpers.SendError(w, http.StatusBadRequest, "Invalid book ID")
		return
	}

	data, err := bookCollection.DeleteOne(context.TODO(), bson.M{"_id": id})
	if err != nil {
		helpers.SendError(w, http.StatusInternalServerError, "Database Error")
		return
	}
	if data.DeletedCount == 0 {
		helpers.SendError(w, http.StatusNotFound, "Book Not Found")
		return
	}

	helpers.SendSuccess(w, "Book deleted successfully", nil)
}

func updateBook(w http.ResponseWriter, r *http.Request) {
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

	data, err := bookCollection.UpdateOne(context.TODO(), bson.M{"_id": id}, bson.D{
		{Key: "$set", Value: updateBookProps},
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(data.MatchedCount)
	helpers.SendSuccess(w, "Book updated successfully", nil)
}
func main() {

	// Use the SetServerAPIOptions() method to set the Stable API version to 1

	serverAPI := options.ServerAPI(options.ServerAPIVersion1)
	opts := options.Client().ApplyURI(os.Getenv("MONGODB")).SetServerAPIOptions(serverAPI)

	// Create a new client and connect to the server
	client, err = mongo.Connect(context.TODO(), opts)
	if err != nil {
		panic(err)
	}
	// dotenv

	// Send a ping to confirm a successful connection
	if err := client.Database("admin").RunCommand(context.TODO(), bson.D{{Key: "ping", Value: 1}}).Err(); err != nil {
		panic(err)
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
	defer func() {
		if err = client.Disconnect(context.TODO()); err != nil {
			panic(err)
		}
	}()

}
