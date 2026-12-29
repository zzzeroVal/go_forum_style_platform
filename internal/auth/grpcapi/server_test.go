package grpcapi

import (
	"context"
	"testing"

	"github.com/zzzeroVal/go_forum_style_platform/internal/auth"
	"github.com/zzzeroVal/go_forum_style_platform/internal/auth/proto"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestCheckTokenRejectsEmptyToken(t *testing.T) {
	generator := auth.NewJWTGenerator("test-keytest-keytest-key")
	sv := &AuthServer{
		jwtGenerator: generator,
	}
	req := &proto.CheckTokenRequest{JwtToken: ""}
	resp, err := sv.CheckToken(context.Background(), req)
	if status.Code(err) != codes.Unauthenticated {
		t.Fatalf("expected Unauthenticated status")
	}
	if resp != nil {
		t.Fatalf("expected nil response")
	}
}

func TestCheckTokenReturnsUserID(t *testing.T) {
	generator := auth.NewJWTGenerator("test-keytest-keytest-key")
	sv := &AuthServer{
		jwtGenerator: generator,
	}
	token, _ := generator.GetUserToken(43)
	req := &proto.CheckTokenRequest{JwtToken: token}
	resp, _ := sv.CheckToken(context.Background(), req)
	if resp.UserID != 43 {
		t.Fatalf("mismatched user ID")
	}
}
