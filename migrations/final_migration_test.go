package migrations_test

import (
	"testing"

	"github.com/YannClodong/selfcloud/selfcloud_backend/database"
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

	org := database.OrganizationEntity{
		Name:        "first-organization",
		Description: ptr("This is my first organization"),
	}
	err = gorm.G[database.OrganizationEntity](gormDb).Create(t.Context(), &org)
	if err != nil {
		t.Fatalf("failed to create organization: %v", err)
	}

	project := database.ProjectEntity{
		Name:           "first-project",
		Description:    ptr("This is my first project description"),
		OrganizationID: org.ID,
	}
	err = gorm.G[database.ProjectEntity](gormDb).Create(t.Context(), &project)
	if err != nil {
		t.Fatalf("failed to create project: %v", err)
	}

	cloudFunction := database.CloudFunctionEntity{
		Name:        "first-function",
		ProjectID:   project.ID,
		Description: ptr("This is my first cloud-function description"),
	}
	err = gorm.G[database.CloudFunctionEntity](gormDb).Create(t.Context(), &cloudFunction)
	if err != nil {
		t.Fatalf("failed to create cloud function: %v", err)
	}

	// Check on cascade deletion
	count, err := gorm.G[database.OrganizationEntity](gormDb).Where("id = ?", org.ID).Delete(t.Context())
	if err != nil {
		t.Fatalf("failed to delete organization: %v", err)
	}

	if count != 1 {
		t.Fatalf("expected to delete 1 organization, but deleted %d", count)
	}

	_, err = gorm.G[database.ProjectEntity](gormDb).Where("id = ?", project.ID).First(t.Context())
	if err == nil {
		t.Fatalf("expected project to be deleted, but it still exists")
	}

	_, err = gorm.G[database.CloudFunctionEntity](gormDb).Where("id = ?", cloudFunction.ID).First(t.Context())
	if err == nil {
		t.Fatalf("expected cloud function to be deleted, but it still exists")
	}
}
