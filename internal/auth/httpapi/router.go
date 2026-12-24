package httpapi

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"github.com/zzzeroVal/go_forum_style_platform/internal/auth"
	"golang.org/x/crypto/bcrypt"
)

type registrationRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}
type registrationHandler struct {
	userRepo *auth.UserRepository
}

func (h *registrationHandler) registration(resp http.ResponseWriter, req *http.Request) {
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
	passHash, err := bcrypt.GenerateFromPassword([]byte(data.Password), bcrypt.DefaultCost)
	if errors.Is(err, bcrypt.ErrPasswordTooLong) {
		resp.WriteHeader(http.StatusBadRequest)
		return
	}
	if err != nil {
		resp.WriteHeader(http.StatusInternalServerError)
		return
	}
	userID, err := h.userRepo.SaveUser(auth.User{
		Email:        data.Email,
		PasswordHash: string(passHash),
	})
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

func NewRouter(repo *auth.UserRepository) *http.ServeMux {
	handler := registrationHandler{userRepo: repo}
	mux := http.NewServeMux()
	mux.HandleFunc("POST /registration", handler.registration)
	return mux
}
