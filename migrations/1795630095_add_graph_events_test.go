package migrations_test

import (
	"database/sql"
	"testing"
	"time"

	migrationtester "github.com/YannClodong/selfcloud/migrations/migration_tester"
	database_graph "github.com/YannClodong/selfcloud/selfcloud_backend/database/graph"
	"github.com/google/uuid"
	"github.com/lib/pq"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

const addGraphEventsMigration = "1795630095_add_graph_events"

func TestAddGraphEventsMigration(t *testing.T) {
	var projectID string
	migrationTester.TestMigration(t, migrationtester.MigrationTestCase{
		Migration: addGraphEventsMigration,
		BeforeMigration: func(t *testing.T, db *sql.DB) {
			var organizationID string
			if err := db.QueryRow("INSERT INTO organizations (name) VALUES ('org') RETURNING id").Scan(&organizationID); err != nil {
				t.Fatal(err)
			}
			if err := db.QueryRow("INSERT INTO projects (name, organization_id) VALUES ('project', $1) RETURNING id", organizationID).Scan(&projectID); err != nil {
				t.Fatal(err)
			}
		},
		AfterMigration: func(t *testing.T, db *sql.DB) {
			gormDB, err := gorm.Open(postgres.New(postgres.Config{Conn: db}), &gorm.Config{})
			if err != nil {
				t.Fatal(err)
			}
			event := database_graph.GraphEventEntity{
				ProjectID:      uuid.MustParse(projectID),
				NodesID:        []uuid.UUID{uuid.New()},
				EdgesID:        []uuid.UUID{uuid.New()},
				DeletedNodesID: []uuid.UUID{uuid.New()},
				DeletedEdgesID: []uuid.UUID{uuid.New()},
			}
			if err := gormDB.Create(&event).Error; err != nil {
				t.Fatalf("create graph event through GORM: %v", err)
			}
			var stored database_graph.GraphEventEntity
			if err := gormDB.First(&stored, "id = ?", event.ID).Error; err != nil {
				t.Fatalf("read graph event through GORM: %v", err)
			}
			if len(stored.NodesID) != 1 || stored.NodesID[0] != event.NodesID[0] ||
				len(stored.EdgesID) != 1 || stored.EdgesID[0] != event.EdgesID[0] ||
				len(stored.DeletedNodesID) != 1 || stored.DeletedNodesID[0] != event.DeletedNodesID[0] ||
				len(stored.DeletedEdgesID) != 1 || stored.DeletedEdgesID[0] != event.DeletedEdgesID[0] {
				t.Fatalf("unexpected UUID arrays in stored event: %+v", stored)
			}
			var eventID string
			var createdAt, updatedAt time.Time
			var nodes, edges, deletedNodes, deletedEdges []string
			if err := db.QueryRow(`
				INSERT INTO graph_events (project_id) VALUES ($1)
				RETURNING id, nodes_id, edges_id, deleted_nodes_id, deleted_edges_id, created_at, updated_at
			`, projectID).Scan(&eventID, pq.Array(&nodes), pq.Array(&edges), pq.Array(&deletedNodes), pq.Array(&deletedEdges), &createdAt, &updatedAt); err != nil {
				t.Fatal(err)
			}
			if _, err := uuid.Parse(eventID); err != nil || createdAt.IsZero() || updatedAt.IsZero() {
				t.Fatalf("invalid event defaults: id=%q, created_at=%v, updated_at=%v, error=%v", eventID, createdAt, updatedAt, err)
			}
			if nodes == nil || edges == nil || deletedNodes == nil || deletedEdges == nil || len(nodes)+len(edges)+len(deletedNodes)+len(deletedEdges) != 0 {
				t.Fatalf("expected empty UUID arrays, got %v %v %v %v", nodes, edges, deletedNodes, deletedEdges)
			}
			nodeID := uuid.New().String()
			if err := db.QueryRow("UPDATE graph_events SET nodes_id = $1 WHERE id = $2 RETURNING nodes_id", pq.Array([]string{nodeID}), eventID).Scan(pq.Array(&nodes)); err != nil {
				t.Fatal(err)
			}
			if len(nodes) != 1 || nodes[0] != nodeID {
				t.Fatalf("unexpected nodes_id: %v", nodes)
			}
			if _, err := db.Exec("INSERT INTO graph_events (project_id) VALUES ($1)", uuid.New().String()); err == nil {
				t.Fatal("expected missing project to violate foreign key")
			}
			if _, err := db.Exec("DELETE FROM projects WHERE id = $1", projectID); err != nil {
				t.Fatal(err)
			}
			var count int
			if err := db.QueryRow("SELECT count(*) FROM graph_events WHERE id = $1", eventID).Scan(&count); err != nil || count != 0 {
				t.Fatalf("event not deleted with project: count=%d, error=%v", count, err)
			}
		},
		AfterRollback: func(t *testing.T, db *sql.DB) {
			var exists bool
			if err := db.QueryRow("SELECT to_regclass('graph_events') IS NOT NULL").Scan(&exists); err != nil || exists {
				t.Fatalf("graph_events exists after rollback: exists=%t, error=%v", exists, err)
			}
		},
	})
}
