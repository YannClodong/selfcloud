package database

import (
	"context"

	"gorm.io/gorm"
)

type IOrganizationRepository interface {
	ListOrganizations(ctx context.Context) ([]OrganizationEntity, error)
	CreateOrganization(ctx context.Context, entity *OrganizationEntity) error
}

type OrganizationRepository struct {
	db *gorm.DB
}

var _ IOrganizationRepository = &OrganizationRepository{}

func (i OrganizationRepository) ListOrganizations(ctx context.Context) ([]OrganizationEntity, error) {
	var organizations []OrganizationEntity
	err := i.db.WithContext(ctx).Find(&organizations).Error
	if err != nil {
		return nil, err
	}
	return organizations, nil
}

func (i OrganizationRepository) CreateOrganization(ctx context.Context, entity *OrganizationEntity) error {
	return i.db.WithContext(ctx).Create(entity).Error
}
