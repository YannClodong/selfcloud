package migrations_test

import (
	"database/sql"
	"fmt"
	"testing"
	"time"

	migrationtester "github.com/YannClodong/selfcloud/migrations/migration_tester"
)

const addTimestampsMigration = "1795630093_add_timestamps"

func TestAddTimestampsMigration(t *testing.T) {
	tableNames := []string{
		"organizations",
		"projects",
		"users",
		"user_projects_habilitations",
		"resources",
		"cloud_functions",
		"graph_nodes",
		"graph_edges",
	}
	migrationTester.TestMigration(t, migrationtester.MigrationTestCase{
		Migration: addTimestampsMigration,
		BeforeMigration: func(t *testing.T, db *sql.DB) {
			var organizationID, projectID, userID, resourceID, nodeID string
			if err := db.QueryRow("INSERT INTO organizations (name) VALUES ('org') RETURNING id").Scan(&organizationID); err != nil {
				t.Fatal(err)
			}
			if err := db.QueryRow("INSERT INTO projects (name, organization_id) VALUES ('project', $1) RETURNING id", organizationID).Scan(&projectID); err != nil {
				t.Fatal(err)
			}
			if err := db.QueryRow("INSERT INTO users (name, email, organization_id) VALUES ('user', 'user@example.test', $1) RETURNING id", organizationID).Scan(&userID); err != nil {
				t.Fatal(err)
			}
			if _, err := db.Exec("INSERT INTO user_projects_habilitations (user_id, project_id, habilitation) VALUES ($1, $2, 'read')", userID, projectID); err != nil {
				t.Fatal(err)
			}
			if err := db.QueryRow("INSERT INTO resources (name, project_id, type) VALUES ('resource', $1, 'cloudfunction') RETURNING id", projectID).Scan(&resourceID); err != nil {
				t.Fatal(err)
			}
			if _, err := db.Exec("INSERT INTO cloud_functions (name, resource_id) VALUES ('function', $1)", resourceID); err != nil {
				t.Fatal(err)
			}
			if err := db.QueryRow("INSERT INTO graph_nodes (project_id, position_x, position_y) VALUES ($1, 0, 0) RETURNING id", projectID).Scan(&nodeID); err != nil {
				t.Fatal(err)
			}
			if _, err := db.Exec("INSERT INTO graph_edges (source_id, target_id, source_handle, target_handle) VALUES ($1, $1, 'source', 'target')", nodeID); err != nil {
				t.Fatal(err)
			}
		},
		AfterMigration: func(t *testing.T, db *sql.DB) {
			for _, tableName := range tableNames {
				var createdAt, updatedAt time.Time
				query := fmt.Sprintf("SELECT created_at, updated_at FROM %s LIMIT 1", tableName)
				if err := db.QueryRow(query).Scan(&createdAt, &updatedAt); err != nil {
					t.Fatalf("read timestamps from %s: %v", tableName, err)
				}
				if createdAt.IsZero() || updatedAt.IsZero() {
					t.Fatalf("timestamps not populated in %s: created_at=%v, updated_at=%v", tableName, createdAt, updatedAt)
				}
			}
		},
		AfterRollback: func(t *testing.T, db *sql.DB) {
			for _, tableName := range tableNames {
				var columnCount int
				if err := db.QueryRow(`
					SELECT count(*) FROM information_schema.columns
					WHERE table_schema = current_schema() AND table_name = $1
					AND column_name IN ('created_at', 'updated_at')
				`, tableName).Scan(&columnCount); err != nil {
					t.Fatalf("check rolled back timestamps on %s: %v", tableName, err)
				}
				if columnCount != 0 {
					t.Fatalf("expected timestamp columns to be removed from %s, found %d", tableName, columnCount)
				}
			}
		},
	})
}
