package service

import (
	"context"

	"github.com/aldi-ardyansah/koda-b10-backend/internal/dto"
	"github.com/aldi-ardyansah/koda-b10-backend/internal/model"
	"github.com/aldi-ardyansah/koda-b10-backend/internal/repository"
)

type MoviesService struct {
	repo *repository.MoviesRepository
}

func NewMoviesService(repo *repository.MoviesRepository) *MoviesService {
	return &MoviesService{repo: repo}
}

func (s *MoviesService) GetAll(ctx context.Context, title, genre string) ([]model.Movie, error) {
	params := dto.NewMoviesSearchParams()
	if title != "" {
		params.Title = &title
	}
	if genre != "" {
		params.Genre = &genre
	}
	return s.repo.GetAll(ctx, params)
}

func (s *MoviesService) GetByID(ctx context.Context, id int) (model.Movie, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *MoviesService) Create(ctx context.Context, body dto.MovieBody) (model.Movie, error) {
	return s.repo.Create(ctx, body)
}

func (s *MoviesService) UpdateByID(ctx context.Context, id int, body dto.MovieBody) (model.Movie, error) {
	return s.repo.UpdateByID(ctx, id, body)
}
