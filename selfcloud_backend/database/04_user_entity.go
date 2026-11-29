package database

import "github.com/google/uuid"

type UserEntity struct {
	ID    string `gorm:"primaryKey"`
	Email string `gorm:"unique;not null"`
	Name  string `gorm:"not null"`

	OrganizationID *uuid.UUID          `gorm:""`
	Organization   *OrganizationEntity `gorm:"foreignKey:OrganizationID"`

	Projects []UserProjectHabilitationEntity `gorm:"foreignKey:UserID"`
}

func (u *UserEntity) TableName() string {
	return "users"
}
