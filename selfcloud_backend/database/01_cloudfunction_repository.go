package database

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

var _ ICloudFunctionRepository = &CloudFunctionRepository{}

func (r *CloudFunctionRepository) GetAll(context context.Context, projectId string, page int, pageSize int) ([]CloudFunctionEntity, error) {
	var cloudFunctions []CloudFunctionEntity
	offset := (page - 1) * pageSize
	if err := r.db.WithContext(context).Where("project_id = ?", projectId).Limit(pageSize).Offset(offset).Find(&cloudFunctions).Error; err != nil {
		return nil, err
	}
	return cloudFunctions, nil
}

func (r *CloudFunctionRepository) GetByID(context context.Context, projectId, id string) (*CloudFunctionEntity, error) {
	var cloudFunction CloudFunctionEntity
	if err := r.db.WithContext(context).First(&cloudFunction, "id = ? AND project_id = ?", id, projectId).Error; err != nil {
		return nil, err
	}
	return &cloudFunction, nil
}
