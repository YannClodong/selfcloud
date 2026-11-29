package database

import (
	"github.com/YannClodong/selfcloud/selfcloud_backend/config"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type Repositories struct {
	CloudFunctionRepository           ICloudFunctionRepository
	ProjectRepository                 IProjectRepository
	OrganizationRepository            IOrganizationRepository
	UserRepository                    IUserRepository
	UserProjectHabilitationRepository IUserProjectHabilitationRepository
}

func GetRepositories(config *config.SelfcloudConfig) (*Repositories, error) {
	db, err := gorm.Open(postgres.Open(config.PostgresDSN), &gorm.Config{})
	if err != nil {
		return nil, err
	}

	return &Repositories{
		CloudFunctionRepository:           &CloudFunctionRepository{db: db},
		ProjectRepository:                 &ProjectRepository{db: db},
		OrganizationRepository:            &OrganizationRepository{db: db},
		UserRepository:                    &UserRepository{db: db},
		UserProjectHabilitationRepository: &UserProjectHabilitationRepository{db: db},
	}, nil
}
