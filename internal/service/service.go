package service

import (
	"errors"

	models "github.com/AuraReaper/dev_signal/internal/models"
	internal "github.com/AuraReaper/dev_signal/internal/repository"
)

type Service struct {
	repo *internal.ArticleRepository
}

func NewService(repo *internal.ArticleRepository) *Service {
	return &Service{
		repo: repo,
	}
}

func (s *Service) CreateArticle(article models.Article) error {
	ok, err := s.repo.CreateArticle(&article)
	if err != nil {
		return err
	}

	if !ok {
		return errors.New("article already present")
	}

	return nil
}

func (s *Service) GetLatestArticle() (*models.Article, error) {
	return s.repo.GetLatestArticle()
}
