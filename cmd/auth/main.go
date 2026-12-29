package main

import (
	"database/sql"
	"log"
	"net"
	"net/http"
	"os"

	"github.com/zzzeroVal/go_forum_style_platform/internal/auth"
	"github.com/zzzeroVal/go_forum_style_platform/internal/auth/grpcapi"
	"github.com/zzzeroVal/go_forum_style_platform/internal/auth/httpapi"
	"github.com/zzzeroVal/go_forum_style_platform/internal/auth/proto"
	"google.golang.org/grpc"

	_ "github.com/jackc/pgx/v5/stdlib"
)

func main() {
	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		log.Fatalf("jwt secret not set")
	}
	jwtGenerator := auth.NewJWTGenerator(jwtSecret)

	grpcServer := grpc.NewServer()
	authServer := grpcapi.NewAuthServer(jwtGenerator)
	proto.RegisterAuthServiceServer(grpcServer, authServer)
	listener, err := net.Listen("tcp", "127.0.0.1:9094")
	if err != nil {
		log.Fatalf("listen for gRPC: %v", err)
	}
	go func() {
		err := grpcServer.Serve(listener)
		if err != nil {
			log.Fatalf("start gRPC: %v", err)
		}
	}()

	db, err := sql.Open("pgx", os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatalf("open database: %v", err)
	}

	err = db.Ping()
	if err != nil {
		log.Fatalf("ping database: %v", err)
	}

	userRepo := auth.NewUserRepository(db)
	userService := auth.NewService(userRepo, jwtGenerator)

	err = http.ListenAndServe(":9099", httpapi.NewRouter(userService))
	if err != nil {
		log.Fatalf("start HTTP server: %v", err)
	}
}
