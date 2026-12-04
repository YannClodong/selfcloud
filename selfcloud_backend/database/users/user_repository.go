package database_users

import (
	"context"

	database_organizations "github.com/YannClodong/selfcloud/selfcloud_backend/database/organizations"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type UserFilter interface {
	ToSql() (string, []interface{})
}

type SearchUserFilter struct {
	Name string
}

func (f *SearchUserFilter) ToSql() (string, []interface{}) {
	return "name LIKE ?", []interface{}{"%" + f.Name + "%"}
}

func SearchUser(name string) UserFilter {
	return &SearchUserFilter{Name: name}
}

type UserWithOrganizationFilter struct {
}

func (f *UserWithOrganizationFilter) ToSql() (string, []interface{}) {
	return "organization_id IS NOT NULL", []interface{}{}
}

func UserWithOrganization() UserFilter {
	return &UserWithOrganizationFilter{}
}

type UserWithoutOrganizationFilter struct {
}

func (f *UserWithoutOrganizationFilter) ToSql() (string, []interface{}) {
	return "organization_id IS NULL", []interface{}{}
}

func UserWithoutOrganization() UserFilter {
	return &UserWithoutOrganizationFilter{}
}

type IEnsureUserHandler interface {
	EnsureUser(ctx context.Context, user *UserEntity) error
	GetByID(ctx context.Context, id string) (*UserEntity, error)
}

type IUserRepository interface {
	IEnsureUserHandler
	ListUsers(ctx context.Context, filters ...UserFilter) ([]*UserEntity, error)
	GetByID(ctx context.Context, id string) (*UserEntity, error)
	SetUserOrganization(ctx context.Context, userID string, organizationID *string) (*database_organizations.OrganizationEntity, error)
	GetUserOrganization(ctx context.Context, userID string) (*database_organizations.OrganizationEntity, error)
}

type UserRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) *UserRepository {
	return &UserRepository{db: db}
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

func (r *UserRepository) ListUsers(ctx context.Context, filters ...UserFilter) ([]*UserEntity, error) {
	var users []*UserEntity
	query := r.db.WithContext(ctx)
	for _, filter := range filters {
		sql, args := filter.ToSql()
		query = query.Where(sql, args...)
	}
	res := query.Find(&users)
	if res.Error != nil {
		return nil, res.Error
	}
	return users, nil
}

func (r *UserRepository) SetUserOrganization(ctx context.Context, userID string, organizationID *string) (_ *database_organizations.OrganizationEntity, resultError error) {
	tx := r.db.WithContext(ctx).Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			panic(r)
		} else if resultError != nil {
			tx.Rollback()
		} else {
			tx.Commit()
		}
	}()

	res := tx.Model(&UserEntity{}).Where("id = ?", userID).Update("organization_id", organizationID)
	if res.Error != nil {
		return nil, res.Error
	}
	if res.RowsAffected == 0 {
		return nil, gorm.ErrRecordNotFound
	}
	var org *database_organizations.OrganizationEntity
	res = tx.First(&org, "id = (SELECT organization_id FROM users WHERE id = ?)", userID)
	if res.Error != nil {
		return nil, res.Error
	}

	return org, nil
}

func (r *UserRepository) GetUserOrganization(ctx context.Context, userID string) (*database_organizations.OrganizationEntity, error) {
	var org *database_organizations.OrganizationEntity
	res := r.db.WithContext(ctx).First(&org, "id = (SELECT organization_id FROM users WHERE id = ?)", userID)
	if res.Error != nil {
		return nil, res.Error
	}
	return org, nil
}
