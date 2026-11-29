package database

import (
	"gorm.io/gorm"
)

type IUserProjectHabilitationRepository interface {
	GetUserProjects(userID string) ([]ProjectEntity, error)
}

type UserProjectHabilitationRepository struct {
	db *gorm.DB
}

func (r *UserProjectHabilitationRepository) GetUserProjects(userID string) ([]ProjectEntity, error) {
	var userProjects []UserProjectHabilitationEntity

	res := r.db.Where("user_id = ?", userID).Joins("Project").Find(&userProjects)
	if res.Error != nil {
		return nil, res.Error
	}

	projects := make([]ProjectEntity, len(userProjects))
	for i, up := range userProjects {
		projects[i] = up.Project
	}

	return projects, nil
}
