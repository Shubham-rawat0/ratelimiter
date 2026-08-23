package utils

import (
	"encoding/json"
	"errors"
	"net/http"
)

type UserIDContextKey struct{}

func RespondWithJSON(w http.ResponseWriter, code int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(data)
}

func RespondWithError(w http.ResponseWriter, err error, code int) {
	if err == nil {
		err = errors.New("internal server error")
	}
	RespondWithJSON(w, code, map[string]string{"error": err.Error()})
}
