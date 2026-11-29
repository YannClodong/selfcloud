package database

import (
	"os"
	"path/filepath"
	"testing"

	migrationtester "github.com/YannClodong/selfcloud/migrations/migration_tester"
	"github.com/google/uuid"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func testDB(t *testing.T) *gorm.DB {
	t.Helper()

	password := os.Getenv("PGPASSWORD")
	if password == "" {
		t.Fatal("PGPASSWORD environment variable is not set")
	}
	tester := migrationtester.MigrationTester{
		DatabaseHostname:   "postgres",
		DatabasePort:       5432,
		DatabaseUser:       "selfcloud",
		DatabasePassword:   password,
		MigrationDirectory: filepath.Join("..", "..", "migrations"),
	}
	sqlDB := tester.GetDbInstance(t)
	tester.MigrateAll(t, sqlDB)
	db, err := gorm.Open(postgres.New(postgres.Config{Conn: sqlDB}), &gorm.Config{})
	if err != nil {
		t.Fatalf("open GORM database: %v", err)
	}
	return db
}

func createOrganization(t *testing.T, db *gorm.DB, name string) OrganizationEntity {
	t.Helper()
	org := OrganizationEntity{Name: name}
	if err := db.Create(&org).Error; err != nil {
		t.Fatalf("create organization fixture: %v", err)
	}
	return org
}

func createProject(t *testing.T, db *gorm.DB, orgID uuid.UUID, name string) ProjectEntity {
	t.Helper()
	project := ProjectEntity{Name: name, OrganizationID: orgID}
	if err := db.Create(&project).Error; err != nil {
		t.Fatalf("create project fixture: %v", err)
	}
	return project
}
