package main

import (
	"database/sql"
	"log"
	"net/http"
	"os"

	"github.com/zzzeroVal/go_forum_style_platform/internal/auth"
	"github.com/zzzeroVal/go_forum_style_platform/internal/auth/httpapi"

	_ "github.com/jackc/pgx/v5/stdlib"
)

func main() {
	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		log.Fatalf("jwt secret not set")
	}
	jwtGenerator := auth.NewJWTGenerator(jwtSecret)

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
