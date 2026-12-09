package apiserver

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"tasktracker/store"
	"testing"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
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

func TestSignup_DefaultRole(t *testing.T) {
	db := setupTestDB(t)

	testStore := store.Store{
		Users: store.NewUserStore(db),
	}

	email := fmt.Sprintf("test-signup-role-%s@example.com", uuid.NewString())
	reqBodyStructure := map[string]string{
		"email":    email,
		"password": "test-password",
	}
	reqBody, err := json.Marshal(reqBodyStructure)
	if err != nil {
		t.Fatalf("failed to marshal request body: %v", err)
	}

	req := httptest.NewRequest("POST", "/auth/signup", bytes.NewReader(reqBody))
	req.Header.Set("Content-Type", "application/json")
	recorder := httptest.NewRecorder()

	server := &ApiServer{store: &testStore}

	t.Cleanup(func() {
		dml_delete_user := `DELETE FROM users WHERE email = $1;`
		ctx := context.Background()
		_, err := db.ExecContext(ctx, dml_delete_user, email)
		if err != nil {
			t.Errorf("failed to delete test user: %v", err)
		}
	})

	server.SignUpHandler(recorder, req)

	if recorder.Code != http.StatusCreated {
		t.Fatalf("expected status %d, got %d", http.StatusCreated, recorder.Code)
	}

	ctx := context.Background()

	dml := `SELECT role FROM users WHERE email = $1;`
	var role store.UserRole
	if err := db.GetContext(ctx, &role, dml, email); err != nil {
		t.Fatalf("failed to fetch test user's role by email: %v", err)
	}

	if role != store.RoleUser {
		t.Fatalf("expected user role %s, got %s", store.RoleUser, role)
	}
}

func TestSignup_CannotAssignAdminRole(t *testing.T) {
	db := setupTestDB(t)

	testStore := store.Store{
		Users: store.NewUserStore(db),
	}

	email := fmt.Sprintf("test-signup-role-%s@example.com", uuid.NewString())
	reqBodyStructure := map[string]string{
		"email":    email,
		"password": "test-password",
		"role":     "admin",
	}
	reqBody, err := json.Marshal(reqBodyStructure)
	if err != nil {
		t.Fatalf("failed to marshal request body: %v", err)
	}

	req := httptest.NewRequest("POST", "/auth/signup", bytes.NewReader(reqBody))
	req.Header.Set("Content-Type", "application/json")
	recorder := httptest.NewRecorder()

	server := &ApiServer{store: &testStore}

	t.Cleanup(func() {
		dml_delete_user := `DELETE FROM users WHERE email = $1;`
		ctx := context.Background()
		_, err := db.ExecContext(ctx, dml_delete_user, email)
		if err != nil {
			t.Errorf("failed to delete test user: %v", err)
		}
	})

	server.SignUpHandler(recorder, req)

	if recorder.Code != http.StatusCreated {
		t.Fatalf("expected status %d, got %d", http.StatusCreated, recorder.Code)
	}

	ctx := context.Background()

	dml := `SELECT role FROM users WHERE email = $1;`
	var createdUserRole store.UserRole
	if err := db.GetContext(ctx, &createdUserRole, dml, email); err != nil {
		t.Fatalf("failed to fetch test user's role by email: %v", err)
	}

	if createdUserRole != store.RoleUser {
		t.Fatalf("expected user role %s, got %s", store.RoleUser, createdUserRole)
	}
}
