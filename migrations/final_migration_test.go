package migrations_test

import (
	"errors"
	"testing"

	database_organizations "github.com/YannClodong/selfcloud/selfcloud_backend/database/organizations"
	database_projects "github.com/YannClodong/selfcloud/selfcloud_backend/database/projects"
	database_cloudfunctions "github.com/YannClodong/selfcloud/selfcloud_backend/database/resources/cloudfunctions"
	database_resources "github.com/YannClodong/selfcloud/selfcloud_backend/database/resources/resources"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func ptr[T any](v T) *T {
	return &v
}

func TestFinalMigration(t *testing.T) {
	db := migrationTester.GetDbInstance(t)
	migrationTester.MigrateAll(t, db)

	gormDb, err := gorm.Open(postgres.New(postgres.Config{
		Conn: db,
	}), &gorm.Config{})
	if err != nil {
		t.Fatalf("failed to open gorm DB: %v", err)
	}

	org := database_organizations.OrganizationEntity{
		Name:        "first-organization",
		Description: ptr("This is my first organization"),
	}
	err = gorm.G[database_organizations.OrganizationEntity](gormDb).Create(t.Context(), &org)
	if err != nil {
		t.Fatalf("failed to create organization: %v", err)
	}

	project := database_projects.ProjectEntity{
		Name:           "first-project",
		Description:    ptr("This is my first project description"),
		OrganizationID: org.ID,
	}
	err = gorm.G[database_projects.ProjectEntity](gormDb).Create(t.Context(), &project)
	if err != nil {
		t.Fatalf("failed to create project: %v", err)
	}

	resource := database_resources.ResourceEntity{
		Name:      "first-function",
		Type:      "cloudfunction",
		ProjectID: project.ID,
	}
	if err := gorm.G[database_resources.ResourceEntity](gormDb).Create(t.Context(), &resource); err != nil {
		t.Fatalf("failed to create resource: %v", err)
	}

	cloudFunction := database_cloudfunctions.CloudFunctionEntity{
		Name:        "first-function",
		ResourceID:  resource.ID,
		Description: ptr("This is my first cloud-function description"),
	}
	err = gorm.G[database_cloudfunctions.CloudFunctionEntity](gormDb).Create(t.Context(), &cloudFunction)
	if err != nil {
		t.Fatalf("failed to create cloud function: %v", err)
	}

	// Check on cascade deletion
	count, err := gorm.G[database_organizations.OrganizationEntity](gormDb).Where("id = ?", org.ID).Delete(t.Context())
	if err != nil {
		t.Fatalf("failed to delete organization: %v", err)
	}

	if count != 1 {
		t.Fatalf("expected to delete 1 organization, but deleted %d", count)
	}

	_, err = gorm.G[database_projects.ProjectEntity](gormDb).Where("id = ?", project.ID).First(t.Context())
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		t.Fatalf("expected project to be deleted, got %v", err)
	}

	_, err = gorm.G[database_resources.ResourceEntity](gormDb).Where("id = ?", resource.ID).First(t.Context())
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		t.Fatalf("expected resource to be deleted, got %v", err)
	}
	_, err = gorm.G[database_cloudfunctions.CloudFunctionEntity](gormDb).Where("resource_id = ?", cloudFunction.ResourceID).First(t.Context())
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		t.Fatalf("expected cloud function to be deleted, got %v", err)
	}
}
