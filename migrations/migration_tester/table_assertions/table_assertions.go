package migrationtester_tableassertions

import (
	"database/sql"
	"testing"
)

type TableAssertion interface {
	CheckWhenUp(t *testing.T, db *sql.DB, tableName string)
	CheckWhenDown(t *testing.T, db *sql.DB, tableName string)
}
