package blog

import (
	"database/sql"
	"fmt"
)

type ArticleRepository struct {
	db *sql.DB
}

func NewArticleRepository(db *sql.DB) *ArticleRepository {
	return &ArticleRepository{db: db}
}

func (a *ArticleRepository) SaveArticle(authorID int, title, body string) (int, error) {
	row := a.db.QueryRow("INSERT INTO articles (author_id, title, body) VALUES ($1, $2, $3) RETURNING id", authorID, title, body)
	var articleID int
	if err := row.Scan(&articleID); err != nil {
		return 0, fmt.Errorf("save article: %w", err)
	}
	return articleID, nil
}
