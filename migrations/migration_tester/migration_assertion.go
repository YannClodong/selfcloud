package migrationtester

import (
	"database/sql"
	"os"
	"path"
	"slices"
	"strconv"
	"strings"
	"testing"

	migrationtester_assertions "github.com/YannClodong/selfcloud/migrations/migration_tester/assertions"
	"github.com/google/uuid"
	_ "github.com/lib/pq"
)

func (mt *MigrationTester) setupDatabase(t *testing.T) (_ *sql.DB, resultError error) {
	t.Helper()

	// Initialize and return the database connection
	dbName := "test_" + strings.Replace(uuid.New().String(), "-", "_", -1)

	var db *sql.DB
	var err error

	conn, err := sql.Open("postgres", "host="+mt.DatabaseHostname+" port="+strconv.Itoa(mt.DatabasePort)+" user="+mt.DatabaseUser+" password="+mt.DatabasePassword+" sslmode=disable")
	if err != nil {
		return nil, err
	}

	_, dbErr := conn.Exec("CREATE DATABASE " + dbName)
	if dbErr != nil {
		return nil, dbErr
	}

	db, err = sql.Open("postgres", "host="+mt.DatabaseHostname+" port="+strconv.Itoa(mt.DatabasePort)+" user="+mt.DatabaseUser+" password="+mt.DatabasePassword+" dbname="+dbName+" sslmode=disable")
	if err != nil {
		return nil, err
	}

	t.Cleanup(func() {
		err := db.Close()
		if err != nil {
			conn.Close()
			return
		}
		_, err = conn.Exec("DROP DATABASE IF EXISTS " + dbName)
		if err != nil {
			t.Fatalf("Failed to drop database: %v", err)
		}
		conn.Close()
	})

	return db, nil
}

type MigrationTester struct {
	DatabaseHostname string
	DatabasePort     int
	DatabaseUser     string
	DatabasePassword string

	MigrationDirectory string
}

type MigrationTestCase struct {
	Migration  string
	Assertions []migrationtester_assertions.MigrationAssertions
}

func (mt *MigrationTester) migrateBefore(t *testing.T, db *sql.DB, migration string) {
	t.Helper()

	files, err := os.ReadDir(mt.MigrationDirectory)
	if err != nil {
		t.Fatalf("Failed to read migration directory: %v", err)
	}
	slices.SortFunc(files, func(a, b os.DirEntry) int {
		return strings.Compare(a.Name(), b.Name())
	})

	for _, file := range files {
		if !strings.HasSuffix(file.Name(), ".sql") {
			continue
		}
		if strings.HasSuffix(file.Name(), ".down.sql") {
			continue
		}

		if migration != "" && strings.HasPrefix(file.Name(), migration) {
			break
		}

		sql, err := os.ReadFile(path.Join(mt.MigrationDirectory, file.Name()))
		if err != nil {
			t.Fatalf("Failed to read previous migration file: %v", err)
		}

		_, err = db.Exec(string(sql))
		if err != nil {
			t.Fatalf("Failed to execute previous migration: %v", err)
		}
	}
}

func (mt *MigrationTester) TestMigration(t *testing.T, testCase MigrationTestCase) {
	t.Helper()

	database, err := mt.setupDatabase(t)
	if err != nil {
		t.Fatalf("Failed to set up database: %v", err)
	}

	mt.migrateBefore(t, database, testCase.Migration)

	migrationSql, err := os.ReadFile(path.Join(mt.MigrationDirectory, testCase.Migration+".up.sql"))
	if err != nil {
		t.Fatalf("Failed to read migration file: %v", err)
	}

	for _, assertion := range testCase.Assertions {
		assertion.BeforeMigration(t, database)
	}

	_, err = database.Exec(string(migrationSql))
	if err != nil {
		t.Fatalf("Failed to execute migration: %v", err)
	}
	for _, assertion := range testCase.Assertions {
		assertion.AfterMigration(t, database)
	}

	rollbackSql, err := os.ReadFile(path.Join(mt.MigrationDirectory, testCase.Migration+".down.sql"))
	if err != nil {
		t.Fatalf("Failed to read rollback file: %v", err)
	}

	_, err = database.Exec(string(rollbackSql))
	if err != nil {
		t.Fatalf("Failed to execute rollback: %v", err)
	}

	for _, assertion := range testCase.Assertions {
		assertion.AfterRollback(t, database)
	}
}

func (mt *MigrationTester) GetDbInstance(t *testing.T) *sql.DB {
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
