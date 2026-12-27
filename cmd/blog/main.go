package main

import (
	"database/sql"
	"log"
	"net/http"
	"os"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/zzzeroVal/go_forum_style_platform/internal/auth"
	"github.com/zzzeroVal/go_forum_style_platform/internal/blog"
	"github.com/zzzeroVal/go_forum_style_platform/internal/blog/api"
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

	articlesRepo := blog.NewArticleRepository(db)
	articlesService := blog.NewService(articlesRepo, jwtGenerator)
	err = http.ListenAndServe(":9098", api.NewRouter(articlesService))
	if err != nil {
		log.Fatalf("start HTTP server: %v", err)
	}
}
