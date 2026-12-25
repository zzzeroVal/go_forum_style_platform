package httpapi

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"github.com/zzzeroVal/go_forum_style_platform/internal/auth"
)

type credentialsRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}
type authHandler struct {
	userService *auth.Service
}

func (h *authHandler) registration(resp http.ResponseWriter, req *http.Request) {
	var data credentialsRequest
	decoder := json.NewDecoder(req.Body)
	err := decoder.Decode(&data)
	if err != nil {
		resp.WriteHeader(http.StatusBadRequest)
		return
	}
	userID, err := h.userService.Registration(data.Email, data.Password)
	if errors.Is(err, auth.ErrInvalidCredentials) {
		resp.WriteHeader(http.StatusBadRequest)
		return
	}
	if err != nil {
		resp.WriteHeader(http.StatusInternalServerError)
		return
	}
	resp.Header().Set("Content-Type", "application/json")
	resp.WriteHeader(http.StatusCreated)
	response := map[string]int{
		"id": userID,
	}
	err = json.NewEncoder(resp).Encode(response)
	if err != nil {
		log.Printf("error: %v", err)
		return
	}
}
func (h *authHandler) authentication(resp http.ResponseWriter, req *http.Request) {
	var data credentialsRequest
	decoder := json.NewDecoder(req.Body)
	err := decoder.Decode(&data)
	if err != nil {
		resp.WriteHeader(http.StatusBadRequest)
		return
	}
	accessToken, err := h.userService.Login(data.Email, data.Password)
	if errors.Is(err, auth.ErrInvalidCredentials) {
		resp.WriteHeader(http.StatusUnauthorized)
		return
	}
	if err != nil {
		resp.WriteHeader(http.StatusInternalServerError)
		log.Printf("bad login: %v", err)
		return
	}
	resp.Header().Set("Content-Type", "application/json")
	response := map[string]string{
		"token": accessToken,
	}
	err = json.NewEncoder(resp).Encode(response)
	if err != nil {
		log.Printf("error: %v", err)
	}
}

func NewRouter(service *auth.Service) *http.ServeMux {
	handler := authHandler{
		userService: service,
	}
	mux := http.NewServeMux()
	mux.HandleFunc("POST /registration", handler.registration)
	mux.HandleFunc("POST /authentication", handler.authentication)
	return mux
}
