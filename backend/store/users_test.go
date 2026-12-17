package store

import (
	"context"
	"database/sql"
	"errors"
	"tasktracker/testutil"
	"testing"

	"github.com/lib/pq"
)

func TestUsers_DefaultRole(t *testing.T) {
	db := testutil.SetupTestDB(t)
	tx := testutil.SetupTestTx(t, db)

	ctx := context.Background()

	userID := testutil.CreateTestUser(ctx, t, tx)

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
	db := testutil.SetupTestDB(t)
	tx := testutil.SetupTestTx(t, db)

	ctx := context.Background()

	userID := testutil.CreateTestUser(ctx, t, tx)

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
		db := testutil.SetupTestDB(t)

		ctx := context.Background()

		userID := testutil.CreateTestUser(ctx, t, db)

		testutil.CleanupTestUser(t, db, userID)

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
		db := testutil.SetupTestDB(t)

		ctx := context.Background()

		userID := testutil.CreateTestUser(ctx, t, db)

		testutil.CleanupTestUser(t, db, userID)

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
		db := testutil.SetupTestDB(t)

		ctx := context.Background()

		userID := testutil.CreateTestUser(ctx, t, db)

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
