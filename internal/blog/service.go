package blog

import (
	"errors"

	"github.com/zzzeroVal/go_forum_style_platform/internal/auth"
)

var (
	ErrInvalidArticle = errors.New("invalid title or body")
)

type Service struct {
	articleRepo  *ArticleRepository
	jwtGenerator *auth.JWTGenerator
}

func NewService(articleRepo *ArticleRepository, jwtGenerator *auth.JWTGenerator) *Service {
	return &Service{
		articleRepo:  articleRepo,
		jwtGenerator: jwtGenerator,
	}
}

func (s *Service) AddArticle(authorID int, title, body string) (int, error) {
	if title == "" || body == "" {
		return 0, ErrInvalidArticle
	}
	articleID, err := s.articleRepo.SaveArticle(authorID, title, body)
	if err != nil {
		return 0, err
	}
	return articleID, nil
}
