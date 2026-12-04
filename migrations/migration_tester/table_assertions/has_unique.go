package migrationtester_tableassertions

import (
	"database/sql"
	"testing"
)

type HasUnique struct {
	ConstraintName string
	Columns        []string
}

var _ TableAssertion = &HasUnique{}

func (h *HasUnique) CheckWhenUp(t *testing.T, db *sql.DB, tableName string) {
	t.Helper()
	row, err := db.Query(`
		SELECT tc.constraint_name, kcu.column_name
		FROM information_schema.table_constraints tc
		JOIN information_schema.key_column_usage kcu
		ON tc.constraint_name = kcu.constraint_name AND tc.table_name = kcu.table_name
		WHERE tc.table_name = $1 AND tc.constraint_type = 'UNIQUE' AND tc.constraint_name = $2
	`, tableName, h.ConstraintName)
	if err != nil {
		t.Fatalf("failed to query unique constraint: %v", err)
	}

	constrainedColumn := make(map[string]bool)
	for row.Next() {
		var constraintName, columnName string
		err := row.Scan(&constraintName, &columnName)
		if err != nil {
			t.Fatalf("failed to scan unique constraint: %v", err)
		}
		constrainedColumn[columnName] = true
	}

	expectedColumns := make(map[string]bool)
	for _, col := range h.Columns {
		expectedColumns[col] = true
	}

	err = row.Err()
	if err != nil {
		t.Fatalf("failed to iterate over unique constraint rows: %v", err)
	}

	for _, col := range h.Columns {
		if !constrainedColumn[col] {
			t.Errorf("Unique constraint '%s' on table '%s' does not include expected column '%s'", h.ConstraintName, tableName, col)
		}
	}

	for col := range constrainedColumn {
		if !expectedColumns[col] {
			t.Errorf("Unique constraint '%s' on table '%s' includes unexpected column '%s'", h.ConstraintName, tableName, col)
		}
	}
}

func (h *HasUnique) CheckWhenDown(t *testing.T, db *sql.DB, tableName string) {
	row := db.QueryRow(`
		SELECT constraint_name
		FROM information_schema.table_constraints
		WHERE table_name = $1 AND constraint_type = 'UNIQUE' AND constraint_name = $2
	`, tableName, h.ConstraintName)
	var constraintName string
	err := row.Scan(&constraintName)
	if err != nil {
		if err == sql.ErrNoRows {
			return
		}
		t.Fatalf("failed to scan unique constraint: %v", err)
	}
	t.Errorf("Unique constraint with the name '%s' still exists on table '%s'", h.ConstraintName, tableName)
}
