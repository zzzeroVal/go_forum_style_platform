package auth

type User struct {
	UserID       int
	Email        string
	PasswordHash string
}
