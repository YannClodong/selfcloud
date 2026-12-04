package migrations_test

import (
	"database/sql"
	"testing"

	migrationtester "github.com/YannClodong/selfcloud/migrations/migration_tester"
)

const addGraphNodeTypeMigration = "1795630094_add_graph_node_type"

func TestAddGraphNodeTypeMigration(t *testing.T) {
	var nodeID string
	migrationTester.TestMigration(t, migrationtester.MigrationTestCase{
		Migration: addGraphNodeTypeMigration,
		BeforeMigration: func(t *testing.T, db *sql.DB) {
			var organizationID, projectID string
			if err := db.QueryRow("INSERT INTO organizations (name) VALUES ('org') RETURNING id").Scan(&organizationID); err != nil {
				t.Fatal(err)
			}
			if err := db.QueryRow("INSERT INTO projects (name, organization_id) VALUES ('project', $1) RETURNING id", organizationID).Scan(&projectID); err != nil {
				t.Fatal(err)
			}
			if err := db.QueryRow("INSERT INTO graph_nodes (project_id, position_x, position_y) VALUES ($1, 0, 0) RETURNING id", projectID).Scan(&nodeID); err != nil {
				t.Fatal(err)
			}
		},
		AfterMigration: func(t *testing.T, db *sql.DB) {
			var nodeType string
			if err := db.QueryRow("SELECT type FROM graph_nodes WHERE id = $1", nodeID).Scan(&nodeType); err != nil {
				t.Fatal(err)
			}
			if nodeType != "" {
				t.Fatalf("expected legacy node type to default to empty, got %q", nodeType)
			}
		},
		AfterRollback: func(t *testing.T, db *sql.DB) {
			var typeColumnCount, nodeCount int
			if err := db.QueryRow(`
				SELECT count(*) FROM information_schema.columns
				WHERE table_schema = current_schema() AND table_name = 'graph_nodes' AND column_name = 'type'
			`).Scan(&typeColumnCount); err != nil {
				t.Fatal(err)
			}
			if typeColumnCount != 0 {
				t.Fatalf("expected type column to be removed, found %d", typeColumnCount)
			}
			if err := db.QueryRow("SELECT count(*) FROM graph_nodes WHERE id = $1", nodeID).Scan(&nodeCount); err != nil {
				t.Fatal(err)
			}
			if nodeCount != 1 {
				t.Fatalf("expected existing graph node to survive rollback, found %d", nodeCount)
			}
		},
	})
}
