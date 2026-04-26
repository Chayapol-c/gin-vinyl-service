package album

import (
	"context"
	"fmt"

	"gorm.io/gorm"
)

type GormAlbumRepository struct {
	db *gorm.DB
}

type AlbumRepository interface {
	GetAll(ctx context.Context, offset, limit int, sortBy, order, title string, minPrice, maxPrice float64) ([]AlbumStorage, int64, error)
	GetByID(ctx context.Context, id string) (*AlbumStorage, error)
	Create(ctx context.Context, album *AlbumStorage) error
	UpdateByID(ctx context.Context, id string, album *AlbumStorage) error
	DeleteByID(ctx context.Context, id string) error
}

func NewAlbumRepo(db *gorm.DB) *GormAlbumRepository {
	return &GormAlbumRepository{db}
}

func (r *GormAlbumRepository) GetAll(ctx context.Context, offset, limit int, sortBy, order, title string, minPrice, maxPrice float64) ([]AlbumStorage, int64, error) {
	var albums []AlbumStorage
	var total int64

	query := r.db.WithContext(ctx).Model(&AlbumStorage{})

	if title != "" {
		query = query.Where("title LIKE ?", "%"+title+"%")
	}

	if minPrice > 0 {
		query = query.Where("price >= ?", minPrice)
	}

	if maxPrice > 0 {
		query = query.Where("price <= ?", maxPrice)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := query.Preload("Artist").Order(sortBy + " " + order).Offset(offset).Limit(limit).Find(&albums).Error; err != nil {
		return nil, 0, err
	}

	return albums, total, nil
}

func (r *GormAlbumRepository) GetByID(ctx context.Context, id string) (*AlbumStorage, error) {
	var album AlbumStorage
	err := r.db.WithContext(ctx).Preload("Artist").Where("id = ?", id).First(&album).Error
	return &album, err
}

func (r *GormAlbumRepository) Create(ctx context.Context, album *AlbumStorage) error {
	if err := r.db.WithContext(ctx).Create(&album).Error; err != nil {
		return fmt.Errorf("create album: %w", err)
	}
	return nil
}

func (r *GormAlbumRepository) UpdateByID(ctx context.Context, id string, album *AlbumStorage) error {

	result := r.db.WithContext(ctx).Where("id = ?", id).Updates(album)
	if result.Error != nil {
		return fmt.Errorf("update album: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

func (r *GormAlbumRepository) DeleteByID(ctx context.Context, id string) error {
	if err := r.db.WithContext(ctx).Delete(&AlbumStorage{}, id).Error; err != nil {
		return fmt.Errorf("delete album: %w", err)
	}
	return nil
}
