package database_resources_repository

import database_resources "github.com/YannClodong/selfcloud/selfcloud_backend/database/resources/resources"

type IResourceRepository interface {
}

type ResourceRepository struct {
}

func GetResources(projectId string) ([]database_resources.ResourceEntity, error) {
	// Implementation for retrieving resources for the specified project
	return nil, nil
}
