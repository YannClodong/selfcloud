package database_organizations

import (
	"context"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type OrganizationFilter interface {
	UpdateQuery(db *gorm.DB) *gorm.DB
}

type SearchOrganizationFilter struct {
	Query string
}

func (f *SearchOrganizationFilter) UpdateQuery(db *gorm.DB) *gorm.DB {
	if f.Query == "" {
		return db
	}
	return db.Where("name LIKE ?", "%"+f.Query+"%")
}

func SearchOrganization(query string) OrganizationFilter {
	return &SearchOrganizationFilter{
		Query: query,
	}
}

type PaginateFilter struct {
	Page     int
	PageSize int
}

func (f *PaginateFilter) UpdateQuery(db *gorm.DB) *gorm.DB {
	if f.Page <= 0 {
		f.Page = 1
	}
	if f.PageSize <= 0 {
		f.PageSize = 10
	}
	offset := (f.Page - 1) * f.PageSize
	return db.Offset(offset).Limit(f.PageSize)
}

func Paginate(page, pageSize int) OrganizationFilter {
	return &PaginateFilter{
		Page:     page,
		PageSize: pageSize,
	}
}

type IOrganizationRepository interface {
	GetOrganizationById(ctx context.Context, orgId uuid.UUID) (*OrganizationEntity, error)
	ListOrganizations(ctx context.Context, filter ...OrganizationFilter) ([]OrganizationEntity, error)
	CreateOrganization(ctx context.Context, entity *OrganizationEntity) error
}

func (i OrganizationRepository) GetOrganizationById(ctx context.Context, orgId uuid.UUID) (*OrganizationEntity, error) {
	var organization OrganizationEntity
	err := i.db.WithContext(ctx).First(&organization, "id = ?", orgId).Error
	if err != nil {
		return nil, err
	}
	return &organization, nil
}

type OrganizationRepository struct {
	db *gorm.DB
}

func NewOrganizationRepository(db *gorm.DB) *OrganizationRepository {
	return &OrganizationRepository{db: db}
}

var _ IOrganizationRepository = &OrganizationRepository{}

func (i OrganizationRepository) ListOrganizations(ctx context.Context, filter ...OrganizationFilter) ([]OrganizationEntity, error) {
	var organizations []OrganizationEntity
	db := i.db.WithContext(ctx)
	for _, f := range filter {
		db = f.UpdateQuery(db)
	}
	err := db.Find(&organizations).Error
	if err != nil {
		return nil, err
	}
	return organizations, nil
}

func (i OrganizationRepository) CreateOrganization(ctx context.Context, entity *OrganizationEntity) error {
	return i.db.WithContext(ctx).Create(entity).Error
}
