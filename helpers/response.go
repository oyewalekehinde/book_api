package helpers

import (
	model "book_api/models"
	"encoding/json"
	"net/http"
)

// SendJSON sets the Content-Type header and encodes v as JSON into the response.
func SendJSON(w http.ResponseWriter, statusCode int, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(v)
}

// SendSuccess writes a successful CustomResponse with the given message and optional data.
func SendSuccess(w http.ResponseWriter, message string, data interface{}) {
	SendJSON(w, http.StatusOK, model.CustomResponse{
		Status:  true,
		Message: message,
		Data:    data,
	})
}

// SendError writes a failed CustomResponse with the given HTTP status code and message.
func SendError(w http.ResponseWriter, statusCode int, message string) {
	SendJSON(w, statusCode, model.CustomResponse{
		Status:  false,
		Message: message,
	})
}
