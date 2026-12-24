package auth

import (
	"database/sql"
	"fmt"
)

type UserRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) *UserRepository {
	repo := &UserRepository{db: db}
	return repo
}

func (rep *UserRepository) SaveUser(u User) (int, error) {
	row := rep.db.QueryRow("INSERT INTO users (email, password_hash) VALUES ($1, $2) RETURNING id", u.Email, u.PasswordHash)
	var userID int
	if err := row.Scan(&userID); err != nil {
		return 0, fmt.Errorf("save user: %w", err)
	}
	return userID, nil
}
