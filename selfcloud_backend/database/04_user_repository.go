package database

import (
	"context"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type IUserRepository interface {
	GetByID(ctx context.Context, id string) (*UserEntity, error)
	EnsureUser(ctx context.Context, user *UserEntity) error
}

type UserRepository struct {
	db *gorm.DB
}

var _ IUserRepository = &UserRepository{}

func (r *UserRepository) GetByID(ctx context.Context, id string) (*UserEntity, error) {
	var user UserEntity
	res := r.db.WithContext(ctx).First(&user, "id = ?", id)
	if res.Error != nil {
		return nil, res.Error
	}
	return &user, nil
}

func (r *UserRepository) EnsureUser(ctx context.Context, user *UserEntity) error {
	res := r.db.WithContext(ctx).Clauses(
		clause.OnConflict{
			Columns:   []clause.Column{{Name: "id"}},
			DoUpdates: clause.AssignmentColumns([]string{"name", "email"}),
		},
	).Create(user)

	return res.Error
}
