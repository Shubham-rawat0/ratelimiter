package utils

import (
	"encoding/json"
	"errors"
	"net/http"
)

func RespondWithJson(w http.ResponseWriter, code int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		RespondWithError(w, errors.New("failed to encode data"), http.StatusInternalServerError)
	}
}

func RespondWithError(w http.ResponseWriter, err error, code int) {
	if err == nil {
		err = errors.New("internal server error")
	}
	RespondWithJson(w, code, map[string]string{"error": err.Error()})
}
