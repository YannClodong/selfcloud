package database

type UserProjectHabilitationEntity struct {
	UserID       string `gorm:"column:user_id;primaryKey"`
	ProjectID    string `gorm:"column:project_id;primaryKey"`
	Habilitation string `gorm:"column:habilitation;not null"`

	Project ProjectEntity `gorm:"foreignKey:ProjectID;references:ID"`
	User    UserEntity    `gorm:"foreignKey:UserID;references:ID"`
}

func (u *UserProjectHabilitationEntity) TableName() string {
	return "user_projects_habilitations"
}
