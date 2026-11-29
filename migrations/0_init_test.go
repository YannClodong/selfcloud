package migrations_test

import (
	"os"

	migrationtester "github.com/YannClodong/selfcloud/migrations/migration_tester"
)

func GetMigrationTester() *migrationtester.MigrationTester {
	pgPassword := os.Getenv("PGPASSWORD")
	if pgPassword == "" {
		panic("PGPASSWORD environment variable is not set")
	}
	return &migrationtester.MigrationTester{
		DatabaseHostname:   "postgres",
		DatabasePort:       5432,
		DatabaseUser:       "selfcloud",
		DatabasePassword:   pgPassword,
		MigrationDirectory: ".",
	}
}

var migrationTester = GetMigrationTester()
