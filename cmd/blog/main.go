package main

import (
	"database/sql"
	"log"
	"net/http"
	"os"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/zzzeroVal/go_forum_style_platform/internal/auth/proto"
	"github.com/zzzeroVal/go_forum_style_platform/internal/blog"
	"github.com/zzzeroVal/go_forum_style_platform/internal/blog/api"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	db, err := sql.Open("pgx", os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatalf("open database: %v", err)
	}

	err = db.Ping()
	if err != nil {
		log.Fatalf("ping database: %v", err)
	}

	conn, err := grpc.NewClient("127.0.0.1:9094", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("create new gRPC channel: %v", err)
	}
	clientAuth := proto.NewAuthServiceClient(conn)

	articlesRepo := blog.NewArticleRepository(db)
	articlesService := blog.NewService(articlesRepo)
	err = http.ListenAndServe(":9098", api.NewRouter(articlesService, clientAuth))
	if err != nil {
		log.Fatalf("start HTTP server: %v", err)
	}
}
