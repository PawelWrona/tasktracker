package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/url"
	"os"
	"testing"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
	"github.com/lib/pq"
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

type testDB interface {
	GetContext(
		ctx context.Context,
		dest any,
		query string,
		args ...any,
	) error
}

func createTestUser(ctx context.Context, t *testing.T, db testDB) int64 {
	t.Helper()

	dml_create_user := `INSERT INTO users (email, password_hash) VALUES($1, $2) RETURNING id;`
	email := fmt.Sprintf("test-default-role-%s@example.com", uuid.NewString())
	password_hash := "test-password-hash"

	var userID int64
	if err := db.GetContext(ctx, &userID, dml_create_user, email, password_hash); err != nil {
		t.Fatalf("failed to create test user: %v", err)
	}

	return userID
}

func cleanupTestUser(t *testing.T, db *sqlx.DB, userID int64) {
	t.Helper()

	t.Cleanup(func() {
		dml_delete_user := `DELETE FROM users WHERE id = $1;`
		ctx := context.Background()
		_, err := db.ExecContext(ctx, dml_delete_user, userID)
		if err != nil {
			t.Errorf("failed to delete test user: %v", err)
		}
	})
}

func TestUsers_DefaultRole(t *testing.T) {
	db := setupTestDB(t)
	tx := setupTestTx(t, db)

	ctx := context.Background()

	userID := createTestUser(ctx, t, tx)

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

	userID := createTestUser(ctx, t, tx)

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

func TestUserStore_RoleByUserId(t *testing.T) {
	t.Run("returns user role", func(t *testing.T) {
		db := setupTestDB(t)

		ctx := context.Background()

		userID := createTestUser(ctx, t, db)

		cleanupTestUser(t, db, userID)

		userStore := NewUserStore(db)

		role, err := userStore.RoleByUserId(ctx, userID)
		if err != nil {
			t.Fatalf("failed to fetch user role: %v", err)
		}

		expectedRole := RoleUser
		if role != expectedRole {
			t.Errorf("expected role %q, got %q", expectedRole, role)
		}
	})

	t.Run("returns admin role", func(t *testing.T) {
		db := setupTestDB(t)

		ctx := context.Background()

		userID := createTestUser(ctx, t, db)

		cleanupTestUser(t, db, userID)

		dml_update_user_role := `UPDATE users SET role = $1 WHERE id = $2;`
		_, err := db.ExecContext(ctx, dml_update_user_role, "admin", userID)
		if err != nil {
			t.Fatalf("failed to change user role to admin: %v", err)
		}

		userStore := NewUserStore(db)

		role, err := userStore.RoleByUserId(ctx, userID)
		if err != nil {
			t.Fatalf("failed to fetch user role: %v", err)
		}

		expectedRole := RoleAdmin
		if role != expectedRole {
			t.Errorf("expected role %q, got %q", expectedRole, role)
		}
	})

	t.Run("returns error when user does not exist", func(t *testing.T) {
		db := setupTestDB(t)

		ctx := context.Background()

		userID := createTestUser(ctx, t, db)

		dml_delete_user := `DELETE FROM users WHERE id = $1;`
		_, err := db.ExecContext(ctx, dml_delete_user, userID)
		if err != nil {
			t.Fatalf("failed to delete test user: %v", err)
		}

		userStore := NewUserStore(db)
		_, err = userStore.RoleByUserId(ctx, userID)
		if err == nil {
			t.Fatal("expected err no rows, but didn't get any error")
		}

		if !errors.Is(err, sql.ErrNoRows) {
			t.Fatalf("expected error %v, got %v", sql.ErrNoRows, err)
		}
	})
}
