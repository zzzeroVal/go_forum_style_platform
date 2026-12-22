package auth

import (
	"database/sql"
	"errors"
)

type UserRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) *UserRepository {
	return nil
}

func (rep *UserRepository) SaveUser(u User) (int, error) {
	return 0, errors.New("save user: not implemented")
}
