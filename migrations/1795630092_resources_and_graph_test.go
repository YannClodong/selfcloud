package migrations_test

import (
	"database/sql"
	"errors"
	"testing"

	migrationtester "github.com/YannClodong/selfcloud/migrations/migration_tester"
	"github.com/lib/pq"
)

const resourcesAndGraphMigration = "1795630092_resources_and_graph"

func TestResourcesAndGraphUpgradeExistingData(t *testing.T) {
	var orgID, projectID, userID, functionID string
	migrationTester.TestMigration(t, migrationtester.MigrationTestCase{
		Migration: resourcesAndGraphMigration,
		BeforeMigration: func(t *testing.T, db *sql.DB) {
			if err := db.QueryRow("INSERT INTO organizations (name) VALUES ('org') RETURNING id").Scan(&orgID); err != nil {
				t.Fatal(err)
			}
			if err := db.QueryRow("INSERT INTO projects (name, organization_id) VALUES ('project', $1) RETURNING id", orgID).Scan(&projectID); err != nil {
				t.Fatal(err)
			}
			if err := db.QueryRow("INSERT INTO users (name, email, organization_id) VALUES ('user', 'user@example.test', $1) RETURNING id", orgID).Scan(&userID); err != nil {
				t.Fatal(err)
			}
			if _, err := db.Exec("INSERT INTO user_projects_habilitations (user_id, project_id, habilitation) VALUES ($1, $2, 'read')", userID, projectID); err != nil {
				t.Fatal(err)
			}
			if err := db.QueryRow("INSERT INTO cloud_functions (name, description, project_id) VALUES ('function', 'description', $1) RETURNING id", projectID).Scan(&functionID); err != nil {
				t.Fatal(err)
			}
			// Some development databases already applied these constraints to version 1.
			if _, err := db.Exec(`
				ALTER TABLE projects ADD CONSTRAINT unique_project_name_by_organization UNIQUE (name, organization_id);
				ALTER TABLE users ADD CONSTRAINT unique_user_email UNIQUE (email);
				ALTER TABLE user_projects_habilitations ADD CONSTRAINT unique_user_project_habilitation UNIQUE (user_id, project_id);
			`); err != nil {
				t.Fatal(err)
			}
		},
		AfterMigration: func(t *testing.T, db *sql.DB) {
			var resourceID, resourceName, resourceType, resourceDescription, resourceProjectID, functionName, functionDescription string
			err := db.QueryRow(`
				SELECT r.id, r.name, r.type, r.description, r.project_id, c.name, c.description
				FROM resources r JOIN cloud_functions c ON c.resource_id = r.id WHERE r.id = $1
			`, functionID).Scan(&resourceID, &resourceName, &resourceType, &resourceDescription, &resourceProjectID, &functionName, &functionDescription)
			if err != nil {
				t.Fatalf("query migrated cloud function: %v", err)
			}
			if resourceID != functionID || resourceName != "function" || resourceType != "cloudfunction" || resourceDescription != "description" || resourceProjectID != projectID || functionName != "function" || functionDescription != "description" {
				t.Fatalf("unexpected migrated function and resource: %q %q %q %q %q %q %q", resourceID, resourceName, resourceType, resourceDescription, resourceProjectID, functionName, functionDescription)
			}
			var habilitation string
			if err := db.QueryRow("SELECT habilitation FROM user_projects_habilitations WHERE user_id = $1 AND project_id = $2", userID, projectID).Scan(&habilitation); err != nil || habilitation != "read" {
				t.Fatalf("user project association not preserved: %q, %v", habilitation, err)
			}
		},
		AfterRollback: func(t *testing.T, db *sql.DB) {
			var restoredID, restoredProjectID, restoredName, restoredDescription string
			err := db.QueryRow("SELECT id, project_id, name, description FROM cloud_functions WHERE id = $1", functionID).
				Scan(&restoredID, &restoredProjectID, &restoredName, &restoredDescription)
			if err != nil || restoredID != functionID || restoredProjectID != projectID || restoredName != "function" || restoredDescription != "description" {
				t.Fatalf("cloud function not restored: %q %q %q %q, %v", restoredID, restoredProjectID, restoredName, restoredDescription, err)
			}
			if err := migrationTester.MigrateUp(db, resourcesAndGraphMigration); err != nil {
				t.Fatalf("reapply upgrade after rollback: %v", err)
			}
			var resourceID string
			if err := db.QueryRow("SELECT id FROM resources WHERE id = $1", functionID).Scan(&resourceID); err != nil || resourceID != functionID {
				t.Fatalf("cloud function not preserved after reapplying upgrade: %q, %v", resourceID, err)
			}
		},
	})
}

func TestResourcesAndGraphUpgradeRejectsDuplicates(t *testing.T) {
	db := migrationTester.GetDbBeforeMigration(t, resourcesAndGraphMigration)
	var orgID, projectID string
	if err := db.QueryRow("INSERT INTO organizations (name) VALUES ('org') RETURNING id").Scan(&orgID); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow("INSERT INTO projects (name, organization_id) VALUES ('project', $1) RETURNING id", orgID).Scan(&projectID); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec("INSERT INTO cloud_functions (name, project_id) VALUES ('duplicate', $1), ('duplicate', $1)", projectID); err != nil {
		t.Fatal(err)
	}
	err := migrationTester.MigrateUp(db, resourcesAndGraphMigration)
	var pqErr *pq.Error
	if !errors.As(err, &pqErr) || pqErr.Code != "23505" {
		t.Fatalf("expected duplicate resource name error, got %v", err)
	}
	var count int
	if err := db.QueryRow("SELECT count(*) FROM cloud_functions WHERE project_id = $1", projectID).Scan(&count); err != nil || count != 2 {
		t.Fatalf("legacy cloud functions not preserved: count=%d, error=%v", count, err)
	}
	var resourcesExist bool
	if err := db.QueryRow("SELECT to_regclass('resources') IS NOT NULL").Scan(&resourcesExist); err != nil || resourcesExist {
		t.Fatalf("failed upgrade left partial schema: exists=%t, error=%v", resourcesExist, err)
	}
}
