package helpers

import (
	"encoding/json"
	"io"
	"net/http"

	"github.com/gorilla/mux"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// DecodeRequestBody reads the request body and unmarshals it into dest.
func DecodeRequestBody(r *http.Request, dest interface{}) error {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		return err
	}
	return json.Unmarshal(body, dest)
}

// ParseObjectID extracts the route variable named key and converts it to an ObjectID.
func ParseObjectID(r *http.Request, key string) (primitive.ObjectID, error) {
	vars := mux.Vars(r)
	return primitive.ObjectIDFromHex(vars[key])
}
