package blog

import (
	"errors"
)

var (
	ErrInvalidArticle = errors.New("invalid title or body")
)

type Service struct {
	articleRepo *ArticleRepository
}

func NewService(articleRepo *ArticleRepository) *Service {
	return &Service{
		articleRepo: articleRepo,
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
