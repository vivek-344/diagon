package database

import (
	"database/sql"
	"errors"
	"strings"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/vivek-344/diagon/services/auth/internal/config"
)

func TestNewPostgres(t *testing.T) {
	cfg := config.DBConfig{
		Host:       "localhost",
		Port:       5432,
		User:       "diagon",
		Password:   "test-password",
		Name:       "diagon",
		SearchPath: "auth",
		SSLMode:    config.SSLDisable,
	}

	t.Run("open failure", func(t *testing.T) {
		old := openSQLDB
		openSQLDB = func(string, string) (*sql.DB, error) {
			return nil, errors.New("open failed")
		}
		t.Cleanup(func() {
			openSQLDB = old
		})

		db, err := NewPostgres(cfg)

		if err == nil {
			t.Fatal("expected error")
		}
		if db != nil {
			t.Fatal("expected nil database")
		}
		if !strings.Contains(err.Error(), "database: open postgres") {
			t.Fatalf("unexpected error: %v", err)
		}
	})

	t.Run("ping failure", func(t *testing.T) {
		mockDB, mock, err := sqlmock.New(
			sqlmock.MonitorPingsOption(true),
		)
		if err != nil {
			t.Fatal(err)
		}

		old := openSQLDB
		openSQLDB = func(string, string) (*sql.DB, error) {
			return mockDB, nil
		}
		t.Cleanup(func() {
			openSQLDB = old
		})

		mock.ExpectPing().WillReturnError(errors.New("database unavailable"))

		db, err := NewPostgres(cfg)

		if err == nil {
			t.Fatal("expected error")
		}
		if db != nil {
			t.Fatal("expected nil database")
		}
		if !strings.Contains(err.Error(), "database: ping postgres") {
			t.Fatalf("unexpected error: %v", err)
		}

		if err := mock.ExpectationsWereMet(); err != nil {
			t.Fatal(err)
		}
	})

	t.Run("success", func(t *testing.T) {
		mockDB, mock, err := sqlmock.New(
			sqlmock.MonitorPingsOption(true),
		)
		if err != nil {
			t.Fatal(err)
		}

		old := openSQLDB
		openSQLDB = func(driver, dsn string) (*sql.DB, error) {
			if driver != "pgx" {
				t.Errorf("expected pgx driver, got %q", driver)
			}
			if !strings.Contains(dsn, "search_path=auth") {
				t.Errorf("expected search_path in DSN, got %q", dsn)
			}
			return mockDB, nil
		}
		t.Cleanup(func() {
			openSQLDB = old
		})

		mock.ExpectPing()

		db, err := NewPostgres(cfg)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if db == nil {
			t.Fatal("expected database connection")
		}

		if err := mock.ExpectationsWereMet(); err != nil {
			t.Fatal(err)
		}

		db.Close()
	})
}
