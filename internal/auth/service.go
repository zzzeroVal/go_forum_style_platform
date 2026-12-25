package auth

import (
	"database/sql"
	"errors"

	"golang.org/x/crypto/bcrypt"
)

var (
	ErrEmailUsed          = errors.New("email already exists")
	ErrInvalidCredentials = errors.New("invalid email or password")
)

type Service struct {
	userRepo     *UserRepository
	jwtGenerator *JWTGenerator
}

func NewService(userRepo *UserRepository, jwtGenerator *JWTGenerator) *Service {
	return &Service{
		userRepo:     userRepo,
		jwtGenerator: jwtGenerator,
	}
}

func (s *Service) Registration(email, password string) (int, error) {
	if email == "" || password == "" {
		return 0, ErrInvalidCredentials
	}
	passHash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if errors.Is(err, bcrypt.ErrPasswordTooLong) {
		return 0, ErrInvalidCredentials
	}
	if err != nil {
		return 0, err
	}
	userID, err := s.userRepo.SaveUser(User{
		Email:        email,
		PasswordHash: string(passHash),
	})
	if err != nil {
		return 0, err
	}
	return userID, nil
}

func (s *Service) Login(email, password string) (string, error) {
	user, err := s.userRepo.GetUserByEmail(email)
	if errors.Is(err, sql.ErrNoRows) {
		return "", ErrInvalidCredentials
	}
	if err != nil {
		return "", err
	}
	err = bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password))
	if errors.Is(err, bcrypt.ErrMismatchedHashAndPassword) {
		return "", ErrInvalidCredentials
	}
	if err != nil {
		return "", err
	}
	accessToken, err := s.jwtGenerator.GetUserToken(user.UserID)
	if err != nil {
		return "", err
	}
	return accessToken, nil
}
