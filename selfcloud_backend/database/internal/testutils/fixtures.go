package testutils

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"

	migrationtester "github.com/YannClodong/selfcloud/migrations/migration_tester"
	database_organizations "github.com/YannClodong/selfcloud/selfcloud_backend/database/organizations"
	database_projects "github.com/YannClodong/selfcloud/selfcloud_backend/database/projects"
	"github.com/google/uuid"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func TestDB(t *testing.T) *gorm.DB {
	t.Helper()

	password := os.Getenv("PGPASSWORD")
	if password == "" {
		t.Fatal("PGPASSWORD environment variable is not set")
	}
	_, filename, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("cannot locate migration directory")
	}
	tester := migrationtester.MigrationTester{
		DatabaseHostname:   "postgres",
		DatabasePort:       5432,
		DatabaseUser:       "selfcloud",
		DatabasePassword:   password,
		MigrationDirectory: filepath.Join(filepath.Dir(filename), "..", "..", "..", "..", "migrations"),
	}
	sqlDB := tester.GetDbInstance(t)
	tester.MigrateAll(t, sqlDB)
	db, err := gorm.Open(postgres.New(postgres.Config{Conn: sqlDB}), &gorm.Config{})
	if err != nil {
		t.Fatalf("open GORM database: %v", err)
	}
	return db
}

func CreateOrganization(t *testing.T, db *gorm.DB, name string) database_organizations.OrganizationEntity {
	t.Helper()
	org := database_organizations.OrganizationEntity{Name: name}
	if err := db.Create(&org).Error; err != nil {
		t.Fatalf("create organization fixture: %v", err)
	}
	return org
}

func CreateProject(t *testing.T, db *gorm.DB, orgID uuid.UUID, name string) database_projects.ProjectEntity {
	t.Helper()
	project := database_projects.ProjectEntity{Name: name, OrganizationID: orgID}
	if err := db.Create(&project).Error; err != nil {
		t.Fatalf("create project fixture: %v", err)
	}
	return project
}
