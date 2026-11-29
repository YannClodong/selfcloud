package migrationtester_tableassertions

import (
	"database/sql"
	"errors"
	"testing"
)

type HasForeignKey struct {
	ForeignKeyName   string
	ColumnName       string
	ReferencedTable  string
	ReferencedColumn string

	CascadeDelete bool
}

var _ TableAssertion = (*HasForeignKey)(nil)

func (h *HasForeignKey) CheckWhenUp(t *testing.T, db *sql.DB, tableName string) {
	t.Helper()
	row := db.QueryRow(`SELECT table_name, column_name FROM information_schema.key_column_usage WHERE constraint_name = $1`, h.ForeignKeyName)
	if row.Err() != nil {
		t.Fatalf("failed to check foreign key: %v", row.Err())
	}

	var fkTable, fkColumn string
	err := row.Scan(&fkTable, &fkColumn)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			t.Errorf("No foreign key found with the name '%s' on column '%s' in table '%s'", h.ForeignKeyName, h.ColumnName, tableName)
			return
		}
		t.Fatalf("failed to scan foreign key: %v", err)
	}
	if fkTable != tableName || fkColumn != h.ColumnName {
		t.Errorf("foreign key does not match expected values: got %s.%s, want %s.%s", fkTable, fkColumn, tableName, h.ColumnName)
		return
	}

	row = db.QueryRow(`SELECT table_name, column_name FROM information_schema.constraint_column_usage WHERE constraint_name = $1`, h.ForeignKeyName)
	if row.Err() != nil {
		t.Fatalf("failed to check foreign key in constraint_column_usage: %v", row.Err())
	}
	var refTable, refColumn string
	err = row.Scan(&refTable, &refColumn)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			t.Errorf("No foreign key found with the name '%s' in constraint_column_usage", h.ForeignKeyName)
			return
		}
		t.Fatalf("failed to scan constraint_column_usage: %v", err)
	}

	if refTable != h.ReferencedTable || refColumn != h.ReferencedColumn {
		t.Errorf("constraint_column_usage does not match expected values: got %s.%s, want %s.%s", refTable, refColumn, h.ReferencedTable, h.ReferencedColumn)
		return
	}

	if h.CascadeDelete {
		var cascadeDelete bool
		err = db.QueryRow(`
			SELECT confdeltype = 'c'
			FROM pg_constraint
			WHERE conname = $1 AND conrelid = to_regclass($2) AND contype = 'f'
		`, h.ForeignKeyName, tableName).Scan(&cascadeDelete)
		if err != nil {
			t.Fatalf("failed to check cascade delete for foreign key '%s' on table '%s': %v", h.ForeignKeyName, tableName, err)
		}
		if !cascadeDelete {
			t.Errorf("expected ON DELETE CASCADE for foreign key '%s' on table '%s'", h.ForeignKeyName, tableName)
		}
	}
}

func (h *HasForeignKey) CheckWhenDown(t *testing.T, db *sql.DB, tableName string) {
}
