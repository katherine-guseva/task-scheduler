package api

import (
	"encoding/json"
	"net/http"
)

type Response struct {
	Error string `json:"error"`
}

func ErrorJson(w http.ResponseWriter, err error, status int) {
	var errStr string
	if err != nil {
		errStr = err.Error()
	}
	r := Response{
		Error: errStr,
	}

	w.Header().Set("Content-Type", "application/json; charset=UTF-8")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(r)
}

func writeEmptyJson(w http.ResponseWriter) error {
	w.Header().Set("Content-Type", "application/json; charset=UTF-8")
	w.WriteHeader(http.StatusOK)
	_, err := w.Write([]byte("{}"))
	return err
}

func writeJson(w http.ResponseWriter, data interface{}) error {
	w.Header().Set("Content-Type", "application/json; charset=UTF-8")
	w.WriteHeader(http.StatusOK)
	return json.NewEncoder(w).Encode(data)
}
