package database_cloudfunctions

import (
	"context"

	"gorm.io/gorm"
)

type ICloudFunctionRepository interface {
	GetAll(context context.Context, projectId string, page int, pageSize int) ([]CloudFunctionEntity, error)
	GetByID(context context.Context, projectId, id string) (*CloudFunctionEntity, error)
}

type CloudFunctionRepository struct {
	db *gorm.DB
}

func NewCloudFunctionRepository(db *gorm.DB) *CloudFunctionRepository {
	return &CloudFunctionRepository{db: db}
}

var _ ICloudFunctionRepository = &CloudFunctionRepository{}

func (r *CloudFunctionRepository) GetAll(context context.Context, projectId string, page int, pageSize int) ([]CloudFunctionEntity, error) {
	var cloudFunctions []CloudFunctionEntity
	offset := (page - 1) * pageSize
	if err := r.db.WithContext(context).Joins("JOIN resources ON resources.id = cloud_functions.resource_id").
		Where("resources.project_id = ?", projectId).Order("cloud_functions.resource_id").
		Limit(pageSize).Offset(offset).Find(&cloudFunctions).Error; err != nil {
		return nil, err
	}
	return cloudFunctions, nil
}

func (r *CloudFunctionRepository) GetByID(context context.Context, projectId, id string) (*CloudFunctionEntity, error) {
	var cloudFunction CloudFunctionEntity
	if err := r.db.WithContext(context).Joins("JOIN resources ON resources.id = cloud_functions.resource_id").
		Where("cloud_functions.resource_id = ? AND resources.project_id = ?", id, projectId).First(&cloudFunction).Error; err != nil {
		return nil, err
	}
	return &cloudFunction, nil
}
