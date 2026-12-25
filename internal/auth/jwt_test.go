package auth

import "testing"

func TestCheckUser(t *testing.T) {
	generator := NewJWTGenerator("test-key-for-jwt")
	token, err := generator.GetUserToken(42)
	if err != nil {
		t.Fatalf("issue token: %v", err)
	}
	userID, err := generator.CheckUserToken(token)
	if err != nil {
		t.Fatalf("check token: %v", err)
	}
	if userID != 42 {
		t.Fatalf("user ID: got %d, want 42", userID)
	}
}
func TestCheckUserTokenRejectsWrongKey(t *testing.T) {
	generator := NewJWTGenerator("test-key-for-jwt")
	generator2 := NewJWTGenerator("test-test-test-test")
	token, err := generator.GetUserToken(42)
	if err != nil {
		t.Fatalf("issue token: %v", err)
	}
	userID, err := generator2.CheckUserToken(token)
	if err == nil {
		t.Fatalf("check token: %v", err)
	}
	if userID != 0 {
		t.Fatalf("user ID: got %d, want 0", userID)
	}
}
