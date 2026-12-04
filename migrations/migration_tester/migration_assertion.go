package migrationtester

import (
	"database/sql"
	"fmt"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	migrationtester_assertions "github.com/YannClodong/selfcloud/migrations/migration_tester/assertions"
	"github.com/google/uuid"
	_ "github.com/lib/pq"
)

func (mt *MigrationTester) setupDatabase(t *testing.T) (*sql.DB, error) {
	t.Helper()

	dbName := "test_" + strings.Replace(uuid.New().String(), "-", "_", -1)
	dsn := url.URL{
		Scheme:   "postgres",
		User:     url.UserPassword(mt.DatabaseUser, mt.DatabasePassword),
		Host:     net.JoinHostPort(mt.DatabaseHostname, strconv.Itoa(mt.DatabasePort)),
		RawQuery: "sslmode=disable",
	}
	conn, err := sql.Open("postgres", dsn.String())
	if err != nil {
		return nil, err
	}

	if _, err := conn.Exec("CREATE DATABASE " + dbName); err != nil {
		if closeErr := conn.Close(); closeErr != nil {
			return nil, fmt.Errorf("create database: %w (close connection: %v)", err, closeErr)
		}
		return nil, err
	}

	var db *sql.DB
	t.Cleanup(func() {
		if db != nil {
			if err := db.Close(); err != nil {
				t.Errorf("failed to close test database: %v", err)
			}
		}
		if _, err := conn.Exec("DROP DATABASE IF EXISTS " + dbName); err != nil {
			t.Errorf("failed to drop test database: %v", err)
		}
		if err := conn.Close(); err != nil {
			t.Errorf("failed to close administrative connection: %v", err)
		}
	})

	dsn.Path = "/" + dbName
	db, err = sql.Open("postgres", dsn.String())
	if err != nil {
		return nil, err
	}
	return db, nil
}

type MigrationTester struct {
	DatabaseHostname string
	DatabasePort     int
	DatabaseUser     string
	DatabasePassword string

	MigrationDirectory string
}

// MigrationTestCase hooks run against the same isolated database at each phase.
// BeforeMigration runs before its corresponding assertions; the other hooks run
// after their corresponding assertions.
type MigrationTestCase struct {
	Migration       string
	Assertions      []migrationtester_assertions.MigrationAssertions
	BeforeMigration func(*testing.T, *sql.DB)
	AfterMigration  func(*testing.T, *sql.DB)
	AfterRollback   func(*testing.T, *sql.DB)
}

func (mt *MigrationTester) migrationFilesBefore(migration string) ([]string, error) {
	if migration != "" && (filepath.Base(migration) != migration || migration == "." || migration == "..") {
		return nil, fmt.Errorf("invalid migration name %q", migration)
	}
	files, err := os.ReadDir(mt.MigrationDirectory)
	if err != nil {
		return nil, fmt.Errorf("read migration directory: %w", err)
	}
	var migrations []string
	found := migration == ""
	for _, file := range files {
		if file.IsDir() || !strings.HasSuffix(file.Name(), ".up.sql") {
			continue
		}
		if file.Name() == migration+".up.sql" {
			found = true
			break
		}
		migrations = append(migrations, file.Name())
	}
	if !found {
		return nil, fmt.Errorf("migration %q not found", migration)
	}
	return migrations, nil
}

func (mt *MigrationTester) runMigration(db *sql.DB, migration, direction string) error {
	if migration == "" || filepath.Base(migration) != migration || migration == "." || migration == ".." {
		return fmt.Errorf("invalid migration name %q", migration)
	}
	name := migration + "." + direction + ".sql"
	content, err := os.ReadFile(filepath.Join(mt.MigrationDirectory, name))
	if err != nil {
		return fmt.Errorf("read migration %s: %w", name, err)
	}
	if _, err := db.Exec(string(content)); err != nil {
		return fmt.Errorf("execute migration %s: %w", name, err)
	}
	return nil
}

// MigrateUp applies one migration and returns its execution error, if any.
func (mt *MigrationTester) MigrateUp(db *sql.DB, migration string) error {
	return mt.runMigration(db, migration, "up")
}

// MigrateDown rolls back one migration and returns its execution error, if any.
func (mt *MigrationTester) MigrateDown(db *sql.DB, migration string) error {
	return mt.runMigration(db, migration, "down")
}

func (mt *MigrationTester) migrateBefore(t *testing.T, db *sql.DB, migration string) {
	t.Helper()
	files, err := mt.migrationFilesBefore(migration)
	if err != nil {
		t.Fatal(err)
	}
	for _, file := range files {
		if err := mt.MigrateUp(db, strings.TrimSuffix(file, ".up.sql")); err != nil {
			t.Fatal(err)
		}
	}
}

// GetDbBeforeMigration creates an isolated database and applies only earlier migrations.
func (mt *MigrationTester) GetDbBeforeMigration(t *testing.T, migration string) *sql.DB {
	t.Helper()
	if migration == "" {
		t.Fatal("migration name must not be empty")
	}
	db := mt.GetDbInstance(t)
	mt.migrateBefore(t, db, migration)
	return db
}

func (mt *MigrationTester) TestMigration(t *testing.T, testCase MigrationTestCase) {
	t.Helper()

	database := mt.GetDbBeforeMigration(t, testCase.Migration)
	if testCase.BeforeMigration != nil {
		testCase.BeforeMigration(t, database)
	}
	for _, assertion := range testCase.Assertions {
		assertion.BeforeMigration(t, database)
	}
	if err := mt.MigrateUp(database, testCase.Migration); err != nil {
		t.Fatal(err)
	}
	for _, assertion := range testCase.Assertions {
		assertion.AfterMigration(t, database)
	}
	if testCase.AfterMigration != nil {
		testCase.AfterMigration(t, database)
	}
	if err := mt.MigrateDown(database, testCase.Migration); err != nil {
		t.Fatal(err)
	}
	for _, assertion := range testCase.Assertions {
		assertion.AfterRollback(t, database)
	}
	if testCase.AfterRollback != nil {
		testCase.AfterRollback(t, database)
	}
}

func (mt *MigrationTester) GetDbInstance(t *testing.T) *sql.DB {
	t.Helper()
	db, err := mt.setupDatabase(t)
	if err != nil {
		t.Fatalf("Failed to set up database: %v", err)
	}
	return db
}

func (mt *MigrationTester) MigrateAll(t *testing.T, db *sql.DB) {
	t.Helper()
	mt.migrateBefore(t, db, "")
}
