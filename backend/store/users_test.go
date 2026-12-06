package store

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"os"
	"testing"

	"github.com/jmoiron/sqlx"
	"github.com/lib/pq"
	_ "github.com/lib/pq"
)

func setupTestDB(t *testing.T) *sqlx.DB {
	t.Helper()

	dbURL := os.Getenv("TEST_DB_URL")
	if dbURL == "" {
		t.Fatal("TEST_DB_URL is not set")
	}

	u, err := url.Parse(dbURL)
	if err != nil {
		t.Fatal("incorrect database URL")
	}

	if u.Path != "/tasktracker_testdb" {
		t.Fatal("test must use tasktracker_testdb")
	}

	db, err := sqlx.Connect("postgres", dbURL)
	if err != nil {
		t.Fatalf("failed to connect to test database: %v", err)
	}

	t.Cleanup(func() {
		if err := db.Close(); err != nil {
			t.Errorf("failed to close test database: %v", err)
		}
	})

	return db
}

func setupTestTx(t *testing.T, db *sqlx.DB) *sqlx.Tx {
	t.Helper()

	tx, err := db.BeginTxx(context.Background(), nil)
	if err != nil {
		t.Fatalf("failed to begin transaction: %v", err)
	}

	t.Cleanup(func() {
		if err := tx.Rollback(); err != nil {
			t.Errorf("failed to rollback transaction: %v", err)
		}
	})

	return tx
}

func TestUsers_DefaultRole(t *testing.T) {
	db := setupTestDB(t)
	tx := setupTestTx(t, db)

	ctx := context.Background()
	dml_create_user := `INSERT INTO users (email, password_hash) VALUES($1, $2) RETURNING id;`
	email := fmt.Sprintf("test-default-role-%d@example.com", os.Getpid())
	password_hash := "test-password-hash"

	var userID int64
	if err := tx.GetContext(ctx, &userID, dml_create_user, email, password_hash); err != nil {
		t.Fatalf("failed to create test user: %v", err)
	}

	dml_get_user_role := `SELECT role FROM users WHERE id = $1;`

	var role UserRole
	if err := tx.GetContext(ctx, &role, dml_get_user_role, userID); err != nil {
		t.Fatalf("failed to fetch user role: %v", err)
	}

	if role != RoleUser {
		t.Errorf("expected role %q, got %q", RoleUser, role)
	}
}

func TestUsers_InvalidRole(t *testing.T) {
	db := setupTestDB(t)
	tx := setupTestTx(t, db)

	ctx := context.Background()
	dml_create_user := `INSERT INTO users (email, password_hash) VALUES($1, $2) RETURNING id;`
	email := fmt.Sprintf("test-default-role-%d@example.com", os.Getpid())
	password_hash := "test-password-hash"

	var userID int64
	if err := tx.GetContext(ctx, &userID, dml_create_user, email, password_hash); err != nil {
		t.Fatalf("failed to create test user: %v", err)
	}

	dml_change_user_role := `UPDATE users SET role = $1 WHERE id = $2;`
	_, err := tx.ExecContext(ctx, dml_change_user_role, "superadmin", userID)
	if err == nil {
		t.Fatal("expected CHECK constraint violation, got nil")
	}

	var pqErr *pq.Error
	if !errors.As(err, &pqErr) {
		t.Fatalf("expected PostgreSQL error, got: %v", err)
	}
	if string(pqErr.Code) != "23514" {
		t.Errorf("expected SQLSTATE 23514, got %s", pqErr.Code)
	}
}
