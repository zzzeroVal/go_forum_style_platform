package httpapi

import (
	"database/sql"
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"github.com/zzzeroVal/go_forum_style_platform/internal/auth"
	"golang.org/x/crypto/bcrypt"
)

type credentialsRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}
type authHandler struct {
	userRepo     *auth.UserRepository
	jwtGenerator *auth.JWTGenerator
}

func (h *authHandler) registration(resp http.ResponseWriter, req *http.Request) {
	var data credentialsRequest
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
func (h *authHandler) authentication(resp http.ResponseWriter, req *http.Request) {
	var data credentialsRequest
	decoder := json.NewDecoder(req.Body)
	err := decoder.Decode(&data)
	if err != nil {
		resp.WriteHeader(http.StatusBadRequest)
		return
	}
	user, err := h.userRepo.GetUserByEmail(data.Email)
	if errors.Is(err, sql.ErrNoRows) { // вот тут вообще не понял сначала момент, что нужно учитывать ошибку sql.ErrNoRows
		resp.WriteHeader(http.StatusUnauthorized)
		return
	}
	if err != nil {
		resp.WriteHeader(http.StatusInternalServerError)
		log.Printf("get user for login: %v", err)
		return
	}
	err = bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(data.Password))
	if errors.Is(err, bcrypt.ErrMismatchedHashAndPassword) {
		resp.WriteHeader(http.StatusUnauthorized)
		return
	}
	if err != nil {
		resp.WriteHeader(http.StatusInternalServerError)
		log.Printf("verify password hash: %v", err)
		return
	}
	accessToken, err := h.jwtGenerator.GetUserToken(user.UserID)
	if err != nil {
		resp.WriteHeader(http.StatusInternalServerError)
		log.Printf("bad token: %v", err)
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

func NewRouter(repo *auth.UserRepository, jwt *auth.JWTGenerator) *http.ServeMux {
	handler := authHandler{
		userRepo:     repo,
		jwtGenerator: jwt,
	}
	mux := http.NewServeMux()
	mux.HandleFunc("POST /registration", handler.registration)
	mux.HandleFunc("POST /authentication", handler.authentication)
	return mux
}
