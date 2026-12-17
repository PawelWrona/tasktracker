package apiserver

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"tasktracker/store"
	"tasktracker/testutil"
	"testing"

	"github.com/google/uuid"
)

func TestGetCurrentUser_ReturnsRole(t *testing.T) {
	t.Run("returns user role", func(t *testing.T) {
		db := testutil.SetupTestDB(t)

		dml_create_user := `INSERT INTO users (email, password_hash) VALUES($1, $2) RETURNING id;`
		email := fmt.Sprintf("test-default-role-%s@example.com", uuid.NewString())
		password_hash := "test-password-hash"

		ctx := context.Background()

		var userID int64
		if err := db.GetContext(ctx, &userID, dml_create_user, email, password_hash); err != nil {
			t.Fatalf("failed to create test user: %v", err)
		}

		t.Cleanup(func() {
			_, err := db.ExecContext(
				context.Background(),
				"DELETE FROM users WHERE id = $1",
				userID,
			)
			if err != nil {
				t.Errorf("failed to delete test user: %v", err)
			}
		})

		req := httptest.NewRequest("GET", "/users/me", nil)
		reqCtx := context.WithValue(
			req.Context(),
			userIdKey,
			userID,
		)
		req = req.WithContext(reqCtx)

		recorder := httptest.NewRecorder()

		testStore := store.Store{
			Users: store.NewUserStore(db),
		}

		server := &ApiServer{store: &testStore}
		server.GetCurrentUserHandler(recorder, req)

		if recorder.Code != http.StatusOK {
			t.Fatalf("expected status %d, got %d", http.StatusOK, recorder.Code)
		}

		var getCurrentUserResponse GetCurrentUserResponse
		if err := json.NewDecoder(recorder.Body).Decode(&getCurrentUserResponse); err != nil {
			t.Fatalf("failed to decode GetCurrentUserHandler response: %v", err)
		}

		if getCurrentUserResponse.Role != store.RoleUser {
			t.Fatalf("expected user role %s, got %s", store.RoleUser, getCurrentUserResponse.Role)
		}
	})

	t.Run("returns admin role", func(t *testing.T) {
		db := testutil.SetupTestDB(t)

		dml_create_user := `INSERT INTO users (email, password_hash) VALUES($1, $2) RETURNING id;`
		email := fmt.Sprintf("test-default-role-%s@example.com", uuid.NewString())
		password_hash := "test-password-hash"

		ctx := context.Background()

		var userID int64
		if err := db.GetContext(ctx, &userID, dml_create_user, email, password_hash); err != nil {
			t.Fatalf("failed to create test user: %v", err)
		}

		t.Cleanup(func() {
			_, err := db.ExecContext(
				context.Background(),
				"DELETE FROM users WHERE id = $1",
				userID,
			)
			if err != nil {
				t.Errorf("failed to delete test user: %v", err)
			}
		})

		dml_update_user_role := `UPDATE users SET role = $1 WHERE id = $2;`
		_, err := db.ExecContext(ctx, dml_update_user_role, "admin", userID)
		if err != nil {
			t.Fatalf("failed to change test user role to admin: %v", err)
		}

		req := httptest.NewRequest("GET", "/users/me", nil)
		reqCtx := context.WithValue(
			req.Context(),
			userIdKey,
			userID,
		)
		req = req.WithContext(reqCtx)

		recorder := httptest.NewRecorder()

		testStore := store.Store{
			Users: store.NewUserStore(db),
		}

		server := &ApiServer{store: &testStore}
		server.GetCurrentUserHandler(recorder, req)

		if recorder.Code != http.StatusOK {
			t.Fatalf("expected status %d, got %d", http.StatusOK, recorder.Code)
		}

		var getCurrentUserResponse GetCurrentUserResponse
		if err := json.NewDecoder(recorder.Body).Decode(&getCurrentUserResponse); err != nil {
			t.Fatalf("failed to decode GetCurrentUserHandler response: %v", err)
		}

		if getCurrentUserResponse.Role != store.RoleAdmin {
			t.Fatalf("expected user role %s, got %s", store.RoleAdmin, getCurrentUserResponse.Role)
		}
	})
}
