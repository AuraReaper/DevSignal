package service

import (
	internal "github.com/AuraReaper/dev_signal/internal/repository"
)

type Service struct {
	repo *internal.Repository
}

func NewService(repo *internal.Repository) *Service {
	return &Service{
		repo: repo,
	}
}
