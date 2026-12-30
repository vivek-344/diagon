package repository

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

func TestUserRepository_FindByEmail_DatabaseError(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	repo := NewUserRepository(db)

	mock.ExpectQuery("SELECT").
		WithArgs("user@example.com").
		WillReturnError(errors.New("database failure"))

	_, err = repo.FindByEmail(
		context.Background(),
		"user@example.com",
	)

	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "find user by email") {
		t.Fatalf("unexpected error: %v", err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestUserRepository_FindByID_ErrorPaths(t *testing.T) {
	tests := []struct {
		name       string
		queryError error
		wantError  error
		wantText   string
	}{
		{
			name:       "not found",
			queryError: sql.ErrNoRows,
			wantError:  ErrUserNotFound,
		},
		{
			name:       "database error",
			queryError: errors.New("database failure"),
			wantText:   "find user by id",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db, mock, err := sqlmock.New()
			if err != nil {
				t.Fatal(err)
			}
			defer db.Close()

			repo := NewUserRepository(db)

			mock.ExpectQuery("SELECT").
				WithArgs("user-123").
				WillReturnError(tt.queryError)

			_, err = repo.FindByID(
				context.Background(),
				"user-123",
			)

			if err == nil {
				t.Fatal("expected error")
			}

			if tt.wantError != nil && !errors.Is(err, tt.wantError) {
				t.Fatalf("expected %v, got %v", tt.wantError, err)
			}

			if tt.wantText != "" &&
				!strings.Contains(err.Error(), tt.wantText) {
				t.Fatalf("unexpected error: %v", err)
			}

			if err := mock.ExpectationsWereMet(); err != nil {
				t.Fatal(err)
			}
		})
	}
}
