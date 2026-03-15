package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

func MakeErrorMessage(message string, err error) string {
	error_message := fmt.Sprintf("%s: %s", message, err.Error())
	return error_message
}

func WriteJSON(w http.ResponseWriter, status int, message string, data interface{}) {
	response := APIResponse{
		Status:  status,
		Message: message,
		Data:    data,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	json.NewEncoder(w).Encode(response)
}
