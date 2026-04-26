package album

import (
	"context"
	"gin-vinyl-service/app/sanitize"
)

type AlbumService interface {
	FindAll(ctx context.Context, offset, limit int, sortBy, order, title string, minPrice, maxPrice float64) ([]AlbumStorage, int64, error)
	FindByID(ctx context.Context, id string) (*AlbumStorage, error)
	Create(ctx context.Context, album *AlbumStorage) error
	Update(ctx context.Context, id string, album *AlbumStorage) error
	Delete(ctx context.Context, id string) error
}

type service struct {
	repo AlbumRepository
}

// Create implements [AlbumService].
func (s *service) Create(ctx context.Context, album *AlbumStorage) error {
	album.Title = sanitize.String(album.Title)

	return s.repo.Create(ctx, album)
}

// Delete implements [AlbumService].
func (s *service) Delete(ctx context.Context, id string) error {
	return s.repo.DeleteByID(ctx, id)
}

// FindAll implements [AlbumService].
func (s *service) FindAll(ctx context.Context, offset int, limit int, sortBy string, order, title string, minPrice, maxPrice float64) ([]AlbumStorage, int64, error) {
	return s.repo.GetAll(ctx, offset, limit, sortBy, order, title, minPrice, maxPrice)
}

// FindByID implements [AlbumService].
func (s *service) FindByID(ctx context.Context, id string) (*AlbumStorage, error) {
	return s.repo.GetByID(ctx, id)
}

// Update implements [AlbumService].
func (s *service) Update(ctx context.Context, id string, album *AlbumStorage) error {
	album.Title = sanitize.String(album.Title)

	return s.repo.UpdateByID(ctx, id, album)
}

func NewService(repo AlbumRepository) AlbumService {
	return &service{repo: repo}
}
