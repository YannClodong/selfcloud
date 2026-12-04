package migrationtester

import (
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	migrationtester_assertions "github.com/YannClodong/selfcloud/migrations/migration_tester/assertions"
	"github.com/lib/pq"
)

func testMigrationTester(t *testing.T, files map[string]string) *MigrationTester {
	t.Helper()
	dir := t.TempDir()
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0600); err != nil {
			t.Fatal(err)
		}
	}
	return &MigrationTester{
		DatabaseHostname:   "postgres",
		DatabasePort:       5432,
		DatabaseUser:       "selfcloud",
		DatabasePassword:   os.Getenv("PGPASSWORD"),
		MigrationDirectory: dir,
	}
}

type phaseAssertion struct {
	phases *[]string
}

func (a *phaseAssertion) BeforeMigration(t *testing.T, db *sql.DB) {
	t.Helper()
	*a.phases = append(*a.phases, "assert before")
	var count int
	if err := db.QueryRow("SELECT count(*) FROM items WHERE id = 4").Scan(&count); err != nil || count != 1 {
		t.Fatalf("fixture unavailable to before assertion: count=%d, error=%v", count, err)
	}
}

func (a *phaseAssertion) AfterMigration(t *testing.T, db *sql.DB) {
	*a.phases = append(*a.phases, "assert up")
}

func (a *phaseAssertion) AfterRollback(t *testing.T, db *sql.DB) {
	*a.phases = append(*a.phases, "assert down")
}

func TestMigrationFilesBefore(t *testing.T) {
	tester := testMigrationTester(t, map[string]string{
		"001_first.up.sql":          "",
		"001_first.down.sql":        "",
		"002_target-earlier.up.sql": "",
		"002_target.up.sql":         "",
		"003_later.up.sql":          "",
		"000_notes.sql":             "",
	})
	if err := os.Mkdir(filepath.Join(tester.MigrationDirectory, "000_directory.up.sql"), 0700); err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name      string
		migration string
		want      []string
		wantError bool
	}{
		{"before target", "002_target", []string{"001_first.up.sql", "002_target-earlier.up.sql"}, false},
		{"all", "", []string{"001_first.up.sql", "002_target-earlier.up.sql", "002_target.up.sql", "003_later.up.sql"}, false},
		{"missing exact target", "002", nil, true},
		{"invalid path", "../002_target", nil, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tester.migrationFilesBefore(tt.migration)
			if (err != nil) != tt.wantError {
				t.Fatalf("migrationFilesBefore(%q): %v", tt.migration, err)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("got %v, want %v", got, tt.want)
			}
		})
	}
}

func TestMigrationLifecycle(t *testing.T) {
	tester := testMigrationTester(t, map[string]string{
		"001_first.up.sql":          "CREATE TABLE items (id integer PRIMARY KEY);",
		"002_target-earlier.up.sql": "INSERT INTO items VALUES (1);",
		"002_target.up.sql":         "INSERT INTO items VALUES (2);",
		"002_target.down.sql":       "DELETE FROM items WHERE id = 2;",
		"003_later.up.sql":          "INSERT INTO items VALUES (3);",
		"000_notes.sql":             "INVALID SQL;",
	})
	if tester.DatabasePassword == "" {
		t.Fatal("PGPASSWORD environment variable is not set")
	}
	var phases []string
	checkIDs := func(t *testing.T, db *sql.DB, want []int) {
		t.Helper()
		rows, err := db.Query("SELECT id FROM items ORDER BY id")
		if err != nil {
			t.Fatal(err)
		}
		defer rows.Close()
		var got []int
		for rows.Next() {
			var id int
			if err := rows.Scan(&id); err != nil {
				t.Fatal(err)
			}
			got = append(got, id)
		}
		if err := rows.Err(); err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("got IDs %v, want %v", got, want)
		}
	}
	tester.TestMigration(t, MigrationTestCase{
		Migration: "002_target",
		Assertions: []migrationtester_assertions.MigrationAssertions{
			&phaseAssertion{phases: &phases},
		},
		BeforeMigration: func(t *testing.T, db *sql.DB) {
			phases = append(phases, "before")
			checkIDs(t, db, []int{1})
			if _, err := db.Exec("INSERT INTO items VALUES (4)"); err != nil {
				t.Fatal(err)
			}
		},
		AfterMigration: func(t *testing.T, db *sql.DB) {
			phases = append(phases, "up")
			checkIDs(t, db, []int{1, 2, 4})
		},
		AfterRollback: func(t *testing.T, db *sql.DB) {
			phases = append(phases, "down")
			checkIDs(t, db, []int{1, 4})
		},
	})
	if !reflect.DeepEqual(phases, []string{"before", "assert before", "assert up", "up", "assert down", "down"}) {
		t.Fatalf("unexpected migration phases: %v", phases)
	}
	db := tester.GetDbInstance(t)
	tester.MigrateAll(t, db)
	checkIDs(t, db, []int{1, 2, 3})
}

func TestMigrationErrors(t *testing.T) {
	tester := testMigrationTester(t, map[string]string{
		"001_first.up.sql":     "CREATE TABLE items (id integer);",
		"002_failure.up.sql":   "CREATE TABLE partial (id integer); SELECT 1/0;",
		"002_failure.down.sql": "INVALID SQL;",
	})
	if tester.DatabasePassword == "" {
		t.Fatal("PGPASSWORD environment variable is not set")
	}
	db := tester.GetDbBeforeMigration(t, "002_failure")
	err := tester.MigrateUp(db, "002_failure")
	var pqErr *pq.Error
	if !errors.As(err, &pqErr) || pqErr.Code != "22012" {
		t.Fatalf("expected wrapped database error, got %v", err)
	}
	var exists bool
	if err := db.QueryRow("SELECT to_regclass('partial') IS NOT NULL").Scan(&exists); err != nil || exists {
		t.Fatalf("failed migration left partial schema: exists=%t, error=%v", exists, err)
	}
	if err := tester.MigrateDown(db, "002_failure"); !errors.As(err, &pqErr) || pqErr.Code != "42601" {
		t.Fatalf("expected rollback error, got %v", err)
	}
	if err := tester.MigrateUp(db, "missing"); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("expected missing migration error, got %v", err)
	}
	if err := tester.MigrateUp(db, "../002_failure"); err == nil {
		t.Fatal("expected invalid migration name error")
	}
}

func TestDatabaseCleanup(t *testing.T) {
	tester := testMigrationTester(t, nil)
	if tester.DatabasePassword == "" {
		t.Fatal("PGPASSWORD environment variable is not set")
	}
	var databaseName string
	t.Run("isolated database", func(t *testing.T) {
		db := tester.GetDbInstance(t)
		if err := db.QueryRow("SELECT current_database()").Scan(&databaseName); err != nil {
			t.Fatal(err)
		}
	})
	db := tester.GetDbInstance(t)
	var exists bool
	if err := db.QueryRow("SELECT EXISTS (SELECT 1 FROM pg_database WHERE datname = $1)", databaseName).Scan(&exists); err != nil || exists {
		t.Fatalf("test database was not removed: exists=%t, error=%v", exists, err)
	}
}
