package grpcapi

import (
	"context"

	"github.com/zzzeroVal/go_forum_style_platform/internal/auth"
	"github.com/zzzeroVal/go_forum_style_platform/internal/auth/proto"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type AuthServer struct {
	jwtGenerator *auth.JWTGenerator
	proto.UnimplementedAuthServiceServer
}

func NewAuthServer(jwtGenerator *auth.JWTGenerator) *AuthServer {
	return &AuthServer{jwtGenerator: jwtGenerator}
}

func (a *AuthServer) CheckToken(ctx context.Context, req *proto.CheckTokenRequest) (*proto.CheckTokenResponse, error) {
	jwtToken := req.GetJwtToken()
	userID, err := a.jwtGenerator.CheckUserToken(jwtToken)
	if err != nil {
		return nil, status.Error(codes.Unauthenticated, "invalid token")
	}
	resp := &proto.CheckTokenResponse{UserID: int32(userID)}
	return resp, nil
}
