package database

import (
	"github.com/YannClodong/selfcloud/selfcloud_backend/config"
	database_graph "github.com/YannClodong/selfcloud/selfcloud_backend/database/graph"
	database_organizations "github.com/YannClodong/selfcloud/selfcloud_backend/database/organizations"
	database_projects "github.com/YannClodong/selfcloud/selfcloud_backend/database/projects"
	database_cloudfunctions "github.com/YannClodong/selfcloud/selfcloud_backend/database/resources/cloudfunctions"
	database_user_project_habilitations "github.com/YannClodong/selfcloud/selfcloud_backend/database/user_project_habilitations"
	database_users "github.com/YannClodong/selfcloud/selfcloud_backend/database/users"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type Repositories struct {
	CloudFunctionRepository           database_cloudfunctions.ICloudFunctionRepository
	ProjectRepository                 database_projects.IProjectRepository
	OrganizationRepository            database_organizations.IOrganizationRepository
	UserRepository                    database_users.IUserRepository
	UserProjectHabilitationRepository database_user_project_habilitations.IUserProjectHabilitationRepository
	GraphRepository                   database_graph.IGraphRepository
}

func GetRepositories(config *config.SelfcloudConfig) (*Repositories, error) {
	db, err := gorm.Open(postgres.Open(config.PostgresDSN), &gorm.Config{})
	if err != nil {
		return nil, err
	}

	return &Repositories{
		CloudFunctionRepository:           database_cloudfunctions.NewCloudFunctionRepository(db),
		ProjectRepository:                 database_projects.NewProjectRepository(db),
		OrganizationRepository:            database_organizations.NewOrganizationRepository(db),
		UserRepository:                    database_users.NewUserRepository(db),
		UserProjectHabilitationRepository: database_user_project_habilitations.NewUserProjectHabilitationRepository(db),
		GraphRepository:                   database_graph.NewGraphRepository(db),
	}, nil
}
