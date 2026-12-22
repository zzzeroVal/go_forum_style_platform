package httpapi

import (
	"encoding/json"
	"net/http"
)

type registrationRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func registration(resp http.ResponseWriter, req *http.Request) {
	var data registrationRequest
	decoder := json.NewDecoder(req.Body)
	err := decoder.Decode(&data)
	if err != nil {
		resp.WriteHeader(http.StatusBadRequest)
		return
	}
	if data.Email == "" || data.Password == "" {
		resp.WriteHeader(http.StatusBadRequest)
		return
	}
}

func NewRouter() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /registration", registration)
	return mux
}
