package testutil

import (
	"context"
	"fmt"
	"testing"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
)

type TestDB interface {
	GetContext(
		ctx context.Context,
		dest any,
		query string,
		args ...any,
	) error
}

func CreateTestUser(ctx context.Context, t *testing.T, db TestDB) int64 {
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

func CreateTestUserWithRole(ctx context.Context, t *testing.T, db *sqlx.DB, role string) int64 {
	t.Helper()

	const dml = `INSERT INTO users (email, password_hash, role) VALUES($1, $2, $3) RETURNING id;`
	email := fmt.Sprintf("test-default-role-%s@example.com", uuid.NewString())
	password_hash := "test-password-hash"

	var userID int64
	if err := db.GetContext(ctx, &userID, dml, email, password_hash, role); err != nil {
		t.Fatalf("failed to create test user: %v", err)
	}

	return userID
}

func CleanupTestUser(t *testing.T, db *sqlx.DB, userID int64) {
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
