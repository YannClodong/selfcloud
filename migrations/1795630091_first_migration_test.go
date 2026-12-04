package migrations_test

import (
	"errors"
	"testing"

	migrationtester "github.com/YannClodong/selfcloud/migrations/migration_tester"
	migrationtester_assertions "github.com/YannClodong/selfcloud/migrations/migration_tester/assertions"
	migrationtester_tableassertions "github.com/YannClodong/selfcloud/migrations/migration_tester/table_assertions"
	"github.com/lib/pq"
)

func TestLatestSchema(t *testing.T) {
	db := migrationTester.GetDbInstance(t)
	migrationTester.MigrateAll(t, db)
	assertions := []migrationtester_assertions.MigrationAssertions{
		&migrationtester_assertions.TableCreated{
			TableName: "projects",
			Expect: []migrationtester_tableassertions.TableAssertion{
				&migrationtester_tableassertions.HasColumn{
					ColumnName: "id",
					Type:       "uuid",
				},
				&migrationtester_tableassertions.HasColumn{
					ColumnName: "name",
					Type:       "character varying",
				},
				&migrationtester_tableassertions.HasColumn{
					ColumnName: "description",
					Type:       "text",
				},
				&migrationtester_tableassertions.HasColumn{
					ColumnName: "organization_id",
					Type:       "uuid",
				},
				&migrationtester_tableassertions.HasForeignKey{
					ForeignKeyName:   "fk_projects_organization_id",
					ColumnName:       "organization_id",
					ReferencedTable:  "organizations",
					ReferencedColumn: "id",
					CascadeDelete:    true,
				},
				&migrationtester_tableassertions.HasUnique{
					ConstraintName: "unique_project_name_by_organization",
					Columns:        []string{"name", "organization_id"},
				},
			},
		},
		&migrationtester_assertions.TableCreated{
			TableName: "organizations",
			Expect: []migrationtester_tableassertions.TableAssertion{
				&migrationtester_tableassertions.HasColumn{
					ColumnName: "id",
					Type:       "uuid",
				},
				&migrationtester_tableassertions.HasColumn{
					ColumnName: "name",
					Type:       "character varying",
				},
				&migrationtester_tableassertions.HasColumn{
					ColumnName: "description",
					Type:       "text",
				},
			},
		},
		&migrationtester_assertions.TableCreated{
			TableName: "resources",
			Expect: []migrationtester_tableassertions.TableAssertion{
				&migrationtester_tableassertions.HasColumn{
					ColumnName: "id",
					Type:       "uuid",
				},
				&migrationtester_tableassertions.HasColumn{
					ColumnName: "name",
					Type:       "character varying",
				},
				&migrationtester_tableassertions.HasColumn{
					ColumnName: "type",
					Type:       "character varying",
				},
				&migrationtester_tableassertions.HasColumn{
					ColumnName: "description",
					Type:       "text",
				},
				&migrationtester_tableassertions.HasColumn{
					ColumnName: "project_id",
					Type:       "uuid",
				},
				&migrationtester_tableassertions.HasForeignKey{
					ForeignKeyName:   "fk_resources_project_id",
					ColumnName:       "project_id",
					ReferencedTable:  "projects",
					ReferencedColumn: "id",
					CascadeDelete:    true,
				},
				&migrationtester_tableassertions.HasUnique{
					ConstraintName: "unique_resource_name_by_project",
					Columns:        []string{"name", "project_id"},
				},
			},
		},
		&migrationtester_assertions.TableCreated{
			TableName: "cloud_functions",
			Expect: []migrationtester_tableassertions.TableAssertion{
				&migrationtester_tableassertions.HasColumn{ColumnName: "resource_id", Type: "uuid"},
				&migrationtester_tableassertions.HasColumn{ColumnName: "name", Type: "character varying"},
				&migrationtester_tableassertions.HasColumn{ColumnName: "description", Type: "text"},
				&migrationtester_tableassertions.HasForeignKey{
					ForeignKeyName: "fk_cloud_functions_resource_id", ColumnName: "resource_id",
					ReferencedTable: "resources", ReferencedColumn: "id", CascadeDelete: true,
				},
			},
		},
		&migrationtester_assertions.TableCreated{
			TableName: "graph_nodes",
			Expect: []migrationtester_tableassertions.TableAssertion{
				&migrationtester_tableassertions.HasColumn{ColumnName: "id", Type: "uuid"},
				&migrationtester_tableassertions.HasColumn{ColumnName: "project_id", Type: "uuid"},
				&migrationtester_tableassertions.HasColumn{ColumnName: "position_x", Type: "double precision"},
				&migrationtester_tableassertions.HasColumn{ColumnName: "position_y", Type: "double precision"},
				&migrationtester_tableassertions.HasColumn{ColumnName: "resource_id", Type: "uuid"},
				&migrationtester_tableassertions.HasForeignKey{
					ForeignKeyName: "fk_graph_nodes_project_id", ColumnName: "project_id",
					ReferencedTable: "projects", ReferencedColumn: "id", CascadeDelete: true,
				},
				&migrationtester_tableassertions.HasForeignKey{
					ForeignKeyName: "fk_graph_nodes_resource_id", ColumnName: "resource_id",
					ReferencedTable: "resources", ReferencedColumn: "id", CascadeDelete: true,
				},
			},
		},
		&migrationtester_assertions.TableCreated{
			TableName: "graph_edges",
			Expect: []migrationtester_tableassertions.TableAssertion{
				&migrationtester_tableassertions.HasColumn{ColumnName: "id", Type: "uuid"},
				&migrationtester_tableassertions.HasColumn{ColumnName: "source_id", Type: "uuid"},
				&migrationtester_tableassertions.HasColumn{ColumnName: "target_id", Type: "uuid"},
				&migrationtester_tableassertions.HasColumn{ColumnName: "source_handle", Type: "character varying"},
				&migrationtester_tableassertions.HasColumn{ColumnName: "target_handle", Type: "character varying"},
				&migrationtester_tableassertions.HasColumn{ColumnName: "resource_id", Type: "uuid"},
				&migrationtester_tableassertions.HasForeignKey{
					ForeignKeyName: "fk_graph_edges_source_node_id", ColumnName: "source_id",
					ReferencedTable: "graph_nodes", ReferencedColumn: "id", CascadeDelete: true,
				},
				&migrationtester_tableassertions.HasForeignKey{
					ForeignKeyName: "fk_graph_edges_target_node_id", ColumnName: "target_id",
					ReferencedTable: "graph_nodes", ReferencedColumn: "id", CascadeDelete: true,
				},
				&migrationtester_tableassertions.HasForeignKey{
					ForeignKeyName: "fk_graph_edges_resource_id", ColumnName: "resource_id",
					ReferencedTable: "resources", ReferencedColumn: "id", CascadeDelete: true,
				},
			},
		},
		&migrationtester_assertions.TableCreated{
			TableName: "users",
			Expect: []migrationtester_tableassertions.TableAssertion{
				&migrationtester_tableassertions.HasColumn{
					ColumnName: "id",
					Type:       "uuid",
				},
				&migrationtester_tableassertions.HasColumn{
					ColumnName: "name",
					Type:       "character varying",
				},
				&migrationtester_tableassertions.HasColumn{
					ColumnName: "email",
					Type:       "character varying",
				},
				&migrationtester_tableassertions.HasColumn{
					ColumnName: "organization_id",
					Type:       "uuid",
				},
				&migrationtester_tableassertions.HasForeignKey{
					ForeignKeyName:   "fk_users_organization_id",
					ColumnName:       "organization_id",
					ReferencedTable:  "organizations",
					ReferencedColumn: "id",
					CascadeDelete:    true,
				},
				&migrationtester_tableassertions.HasUnique{
					ConstraintName: "unique_user_email",
					Columns:        []string{"email"},
				},
			},
		},
		&migrationtester_assertions.TableCreated{
			TableName: "user_projects_habilitations",
			Expect: []migrationtester_tableassertions.TableAssertion{
				&migrationtester_tableassertions.HasColumn{
					ColumnName: "user_id",
					Type:       "uuid",
				},
				&migrationtester_tableassertions.HasColumn{
					ColumnName: "project_id",
					Type:       "uuid",
				},
				&migrationtester_tableassertions.HasColumn{
					ColumnName: "habilitation",
					Type:       "character varying",
				},
				&migrationtester_tableassertions.HasForeignKey{
					ForeignKeyName:   "fk_user_projects_habilitations_user_id",
					ColumnName:       "user_id",
					ReferencedTable:  "users",
					ReferencedColumn: "id",
					CascadeDelete:    true,
				},
				&migrationtester_tableassertions.HasForeignKey{
					ForeignKeyName:   "fk_user_projects_habilitations_project_id",
					ColumnName:       "project_id",
					ReferencedTable:  "projects",
					ReferencedColumn: "id",
					CascadeDelete:    true,
				},
				&migrationtester_tableassertions.HasUnique{
					ConstraintName: "unique_user_project_habilitation",
					Columns:        []string{"user_id", "project_id"},
				},
			},
		},
	}
	for _, assertion := range assertions {
		assertion.AfterMigration(t, db)
	}
}

func Test1795630091FirstMigration(t *testing.T) {
	migrationTester.TestMigration(t, migrationtester.MigrationTestCase{
		Migration: "1795630091_first_migration",
		Assertions: []migrationtester_assertions.MigrationAssertions{
			&migrationtester_assertions.TableCreated{TableName: "organizations"},
			&migrationtester_assertions.TableCreated{TableName: "projects"},
			&migrationtester_assertions.TableCreated{TableName: "users"},
			&migrationtester_assertions.TableCreated{TableName: "user_projects_habilitations"},
			&migrationtester_assertions.TableCreated{
				TableName: "cloud_functions",
				Expect: []migrationtester_tableassertions.TableAssertion{
					&migrationtester_tableassertions.HasColumn{ColumnName: "id", Type: "uuid"},
					&migrationtester_tableassertions.HasColumn{ColumnName: "project_id", Type: "uuid"},
					&migrationtester_tableassertions.HasForeignKey{
						ForeignKeyName: "fk_cloud_functions_project_id", ColumnName: "project_id",
						ReferencedTable: "projects", ReferencedColumn: "id", CascadeDelete: true,
					},
				},
			},
		},
	})
}

func Test1795630092ResourcesAndGraph(t *testing.T) {
	migrationTester.TestMigration(t, migrationtester.MigrationTestCase{
		Migration: "1795630092_resources_and_graph",
		Assertions: []migrationtester_assertions.MigrationAssertions{
			&migrationtester_assertions.TableCreated{TableName: "resources"},
			&migrationtester_assertions.TableCreated{TableName: "graph_nodes"},
			&migrationtester_assertions.TableCreated{TableName: "graph_edges"},
		},
	})
}

func TestLatestSchemaForeignKeys(t *testing.T) {
	db := migrationTester.GetDbInstance(t)
	migrationTester.MigrateAll(t, db)

	for _, table := range []string{"projects", "resources", "cloud_functions"} {
		var count, cascading int
		err := db.QueryRow(`
			SELECT count(*), count(*) FILTER (WHERE confdeltype = 'c') FROM pg_constraint
			WHERE conrelid = $1::regclass AND contype = 'f'
		`, table).Scan(&count, &cascading)
		if err != nil || count != 1 || cascading != 1 {
			t.Fatalf("%s: expected one cascading foreign key, got %d foreign keys and %d cascading: %v", table, count, cascading, err)
		}
	}

	var organizationID string
	if err := db.QueryRow("INSERT INTO organizations (name) VALUES ('org') RETURNING id").Scan(&organizationID); err != nil {
		t.Fatal(err)
	}
	createProject := func() (string, string) {
		t.Helper()
		var id, resourceID string
		if err := db.QueryRow("INSERT INTO projects (name, organization_id) VALUES ('project', $1) RETURNING id", organizationID).Scan(&id); err != nil {
			t.Fatal(err)
		}
		if err := db.QueryRow("INSERT INTO resources (name, type, project_id) VALUES ('function', 'cloudfunction', $1) RETURNING id", id).Scan(&resourceID); err != nil {
			t.Fatal(err)
		}
		if _, err := db.Exec("INSERT INTO cloud_functions (name, resource_id) VALUES ('function', $1)", resourceID); err != nil {
			t.Fatal(err)
		}
		return id, resourceID
	}
	projectID, resourceID := createProject()
	if _, err := db.Exec("INSERT INTO cloud_functions (name, resource_id) VALUES ('duplicate', $1)", resourceID); err == nil {
		t.Fatal("expected cloud function resource_id to be unique")
	} else {
		var pqErr *pq.Error
		if !errors.As(err, &pqErr) || pqErr.Code != "23505" {
			t.Fatalf("expected unique violation for cloud function resource_id, got %v", err)
		}
	}
	if _, err := db.Exec("DELETE FROM projects WHERE id = $1", projectID); err != nil {
		t.Fatal(err)
	}
	var count int
	for _, table := range []string{"resources", "cloud_functions"} {
		if err := db.QueryRow("SELECT count(*) FROM " + table).Scan(&count); err != nil || count != 0 {
			t.Fatalf("project deletion should delete %s: count=%d, error=%v", table, count, err)
		}
	}

	createProject()
	if _, err := db.Exec("DELETE FROM organizations WHERE id = $1", organizationID); err != nil {
		t.Fatal(err)
	}
	for _, table := range []string{"projects", "resources", "cloud_functions"} {
		if err := db.QueryRow("SELECT count(*) FROM " + table).Scan(&count); err != nil || count != 0 {
			t.Fatalf("organization deletion should delete %s: count=%d, error=%v", table, count, err)
		}
	}

	for _, query := range []string{
		"INSERT INTO projects (name, organization_id) VALUES ('orphan', $1)",
		"INSERT INTO resources (name, type, project_id) VALUES ('orphan', 'cloudfunction', $1)",
		"INSERT INTO cloud_functions (name, resource_id) VALUES ('orphan', $1)",
	} {
		_, err := db.Exec(query, organizationID)
		var pqErr *pq.Error
		if !errors.As(err, &pqErr) || pqErr.Code != "23503" {
			t.Fatalf("expected foreign key violation, got %v", err)
		}
	}
}
