package migrationtester_assertions

import (
	"database/sql"
	"testing"

	migrationtester_tableassertions "github.com/YannClodong/selfcloud/migrations/migration_tester/table_assertions"
)

type TableCreated struct {
	TableName string
	Expect    []migrationtester_tableassertions.TableAssertion
}

func (tc *TableCreated) BeforeMigration(t *testing.T, db *sql.DB) {
	t.Helper()

	// Check table don't exists
	var exists bool
	err := db.QueryRow("SELECT EXISTS (SELECT 1 FROM information_schema.tables WHERE table_name = $1)", tc.TableName).Scan(&exists)
	if err != nil {
		t.Errorf("Failed to check if table exists: %v", err)
		return
	}
	if exists {
		t.Errorf("Table %s already exists before migration", tc.TableName)
		return
	}
}
func (tc *TableCreated) AfterMigration(t *testing.T, db *sql.DB) {
	t.Helper()

	// Check table exists after migration
	var exists bool
	err := db.QueryRow("SELECT EXISTS (SELECT 1 FROM information_schema.tables WHERE table_name = $1)", tc.TableName).Scan(&exists)
	if err != nil {
		t.Errorf("Failed to check if table exists: %v", err)
		return
	}
	if !exists {
		t.Errorf("Table %s does not exist after migration", tc.TableName)
		return
	}
	for _, assertion := range tc.Expect {
		assertion.CheckWhenUp(t, db, tc.TableName)
	}
}
func (tc *TableCreated) AfterRollback(t *testing.T, db *sql.DB) {
	t.Helper()

	// Check table doesn't exist after rollback
	var exists bool
	err := db.QueryRow("SELECT EXISTS (SELECT 1 FROM information_schema.tables WHERE table_name = $1)", tc.TableName).Scan(&exists)
	if err != nil {
		t.Errorf("Failed to check if table exists: %v", err)
		return
	}
	if exists {
		t.Errorf("Table %s still exists after rollback", tc.TableName)
		return
	}
}
