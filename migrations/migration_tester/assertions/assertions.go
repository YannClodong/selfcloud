package migrationtester_assertions

import (
	"database/sql"
	"testing"
)

type MigrationAssertions interface {
	BeforeMigration(t *testing.T, db *sql.DB)
	AfterMigration(t *testing.T, db *sql.DB)
	AfterRollback(t *testing.T, db *sql.DB)
}
