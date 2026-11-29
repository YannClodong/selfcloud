package migrationtester_tableassertions

import (
	"database/sql"
	"errors"
	"testing"
)

type HasColumn struct {
	ColumnName string
	Type       string
}

func (hf *HasColumn) CheckWhenUp(t *testing.T, db *sql.DB, tableName string) {
	t.Helper()

	var dataType string

	row := db.QueryRow("SELECT data_type FROM information_schema.columns WHERE table_name = $1 AND column_name = $2", tableName, hf.ColumnName)
	if row.Err() != nil {
		t.Fatalf("Failed to query column information: %v", row.Err())
	}
	err := row.Scan(&dataType)
	if errors.Is(err, sql.ErrNoRows) {
		t.Errorf("column '%s' not found in table '%s'", hf.ColumnName, tableName)
		return
	}
	if err != nil {
		t.Errorf("Failed to scan column information: %v", err)
		return
	}
	if dataType != hf.Type {
		t.Errorf("Field \"%s\" in table %s has type %s, expected %s", hf.ColumnName, tableName, dataType, hf.Type)
		return
	}
}

func (hf *HasColumn) CheckWhenDown(t *testing.T, db *sql.DB, tableName string) {
	t.Helper()
	var exists bool
	err := db.QueryRow("SELECT EXISTS (SELECT 1 FROM information_schema.columns WHERE table_name = $1 AND column_name = $2 AND data_type = $3)", tableName, hf.ColumnName, hf.Type).Scan(&exists)
	if err != nil {
		t.Errorf("Failed to check if field exists: %v", err)
		return
	}
	if exists {
		t.Errorf("Field \"%s\" of type %s still exists in table %s", hf.ColumnName, hf.Type, tableName)
		return
	}
}
