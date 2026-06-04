package user

import (
	"context"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

func (repo *Repository) Create(ctx context.Context, usr *User) error {
	return repo.db.WithContext(ctx).Create(usr).Error
}

func (repo *Repository) GetByExternalID(ctx context.Context, id uuid.UUID) (*User, error) {
	var usr User
	if err := repo.db.WithContext(ctx).Where("external_id = ?", id).First(&usr).Error; err != nil {
		return nil, err
	}
	return &usr, nil
}
