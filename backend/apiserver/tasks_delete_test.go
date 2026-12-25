package apiserver

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"net/http/httptest"
	"strconv"
	"tasktracker/store"
	"tasktracker/testutil"
	"testing"

	"github.com/jmoiron/sqlx"
)

func executeDeleteTaskRequest(ctx context.Context, db *sqlx.DB, userID *int64, taskID string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodDelete, "/tasks/"+taskID, nil)
	req.SetPathValue("task_id", taskID)

	if userID != nil {
		ctx = context.WithValue(ctx, userIdKey, *userID)
	}
	req = req.WithContext(ctx)

	recorder := httptest.NewRecorder()

	testStore := store.Store{
		Tasks: store.NewTaskStore(db),
		Users: store.NewUserStore(db),
	}
	apiserver := &ApiServer{store: &testStore}
	apiserver.DeleteTaskHandler(recorder, req)

	return recorder
}

func TestDeleteTaskHandler(t *testing.T) {
	testCases := []struct {
		name                string
		role                store.UserRole
		isCreator           bool
		unauthenticated     bool
		deleteBeforeRequest bool
		invalidTaskID       string
		expectedStatus      int
		expectedTaskExists  bool
	}{
		{
			name:               "admin deletes task they created",
			role:               store.RoleAdmin,
			isCreator:          true,
			expectedStatus:     http.StatusNoContent,
			expectedTaskExists: false,
		},
		{
			name:               "admin deletes task they did not create",
			role:               store.RoleAdmin,
			isCreator:          false,
			expectedStatus:     http.StatusNoContent,
			expectedTaskExists: false,
		},
		{
			name:               "user deletes task they created",
			role:               store.RoleUser,
			isCreator:          true,
			expectedStatus:     http.StatusNoContent,
			expectedTaskExists: false,
		},
		{
			name:               "user cannot delete task they did not create",
			role:               store.RoleUser,
			isCreator:          false,
			expectedStatus:     http.StatusForbidden,
			expectedTaskExists: true,
		},
		{
			name:                "user deletes task that does not exist",
			role:                store.RoleUser,
			isCreator:           true,
			deleteBeforeRequest: true,
			expectedStatus:      http.StatusNotFound,
			expectedTaskExists:  false,
		},
		{
			name:               "wrong taskID in URL path",
			role:               store.RoleUser,
			isCreator:          true,
			invalidTaskID:      "abc",
			expectedStatus:     http.StatusBadRequest,
			expectedTaskExists: true,
		},
		{
			name:               "unauthenticated user cannot delete task",
			role:               store.RoleUser,
			isCreator:          true,
			unauthenticated:    true,
			expectedStatus:     http.StatusUnauthorized,
			expectedTaskExists: true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			db := testutil.SetupTestDB(t)

			ctx := context.Background()

			//prepare user
			userID := testutil.CreateTestUserWithRole(ctx, t, db, string(tc.role))
			testutil.CleanupTestUser(t, db, userID)

			creatorID := userID
			if !tc.isCreator {
				creatorID = testutil.CreateTestUser(ctx, t, db)
				testutil.CleanupTestUser(t, db, creatorID)
			}

			//prepare task create by user
			taskID := testutil.CreateTestTask(ctx, t, db, creatorID)
			if tc.deleteBeforeRequest {
				_, err := db.ExecContext(
					ctx,
					`DELETE FROM tasks WHERE id = $1;`,
					taskID,
				)
				if err != nil {
					t.Fatalf("failed to prepare missing task: %v", err)
				}
			}
			testutil.CleanupTestTask(t, db, taskID)

			requestTaskID := strconv.FormatInt(taskID, 10)
			if tc.invalidTaskID != "" {
				requestTaskID = tc.invalidTaskID
			}

			requestUserID := &userID
			if tc.unauthenticated {
				requestUserID = nil
			}

			recorder := executeDeleteTaskRequest(
				ctx, db, requestUserID, requestTaskID,
			)

			if recorder.Code != tc.expectedStatus {
				t.Fatalf("expected status %d, got %d", tc.expectedStatus, recorder.Code)
			}

			const dmlGetTaskById = `SELECT * FROM tasks WHERE id = $1;`
			var task store.Task
			err := db.GetContext(ctx, &task, dmlGetTaskById, taskID)
			if tc.expectedTaskExists {
				if err != nil {
					t.Fatalf("expected task to exist, got %v", err)
				}
			} else {
				if !errors.Is(err, sql.ErrNoRows) {
					t.Fatalf("expected sql.ErrNoRows, got %v", err)
				}
			}
		})
	}
}
