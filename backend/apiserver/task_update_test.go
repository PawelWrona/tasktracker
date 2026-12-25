package apiserver

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"tasktracker/store"
	"tasktracker/testutil"
	"testing"

	"github.com/jmoiron/sqlx"
)

func executeUpdateTaskRequest(ctx context.Context, db *sqlx.DB, userID *int64, taskID string, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPatch, "/tasks/"+taskID, strings.NewReader(body))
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
	apiserver.UpdateTaskHandler(recorder, req)

	return recorder
}

func TestUpdateTaskHandler(t *testing.T) {
	testCases := []struct {
		name                string
		role                store.UserRole
		isCreator           bool
		isAssigned          bool
		unauthenticated     bool
		deleteBeforeRequest bool
		invalidTaskID       string
		requestBody         string
		expectedStatus      int
		expectedTitle       string
		expectedTaskStatus  string
		expectedPriority    string
	}{
		{
			name:               "admin updates own task",
			role:               store.RoleAdmin,
			isCreator:          true,
			requestBody:        `{"title":"Updated task"}`,
			expectedStatus:     http.StatusNoContent,
			expectedTitle:      "Updated task",
			expectedTaskStatus: "todo",
			expectedPriority:   "medium",
		},
		{
			name:               "admin updates another user's task",
			role:               store.RoleAdmin,
			isCreator:          false,
			requestBody:        `{"title":"Updated task"}`,
			expectedStatus:     http.StatusNoContent,
			expectedTitle:      "Updated task",
			expectedTaskStatus: "todo",
			expectedPriority:   "medium",
		},
		{
			name:               "creator updates own task",
			role:               store.RoleUser,
			isCreator:          true,
			requestBody:        `{"title":"Updated task","priority":"high"}`,
			expectedStatus:     http.StatusNoContent,
			expectedTitle:      "Updated task",
			expectedTaskStatus: "todo",
			expectedPriority:   "high",
		},
		{
			name:               "creator changes task status",
			role:               store.RoleUser,
			isCreator:          true,
			requestBody:        `{"status":"done"}`,
			expectedStatus:     http.StatusNoContent,
			expectedTitle:      "Test task",
			expectedTaskStatus: "done",
			expectedPriority:   "medium",
		},
		{
			name:               "assigned user changes status",
			role:               store.RoleUser,
			isAssigned:         true,
			requestBody:        `{"status":"done"}`,
			expectedStatus:     http.StatusNoContent,
			expectedTitle:      "Test task",
			expectedTaskStatus: "done",
			expectedPriority:   "medium",
		},
		{
			name:               "creator and assignee updates task",
			role:               store.RoleUser,
			isCreator:          true,
			isAssigned:         true,
			requestBody:        `{"title":"Updated task","status":"done"}`,
			expectedStatus:     http.StatusNoContent,
			expectedTitle:      "Updated task",
			expectedTaskStatus: "done",
			expectedPriority:   "medium",
		},
		{
			name:               "assigned user cannot change title",
			role:               store.RoleUser,
			isAssigned:         true,
			requestBody:        `{"title":"Updated task"}`,
			expectedStatus:     http.StatusForbidden,
			expectedTitle:      "Test task",
			expectedTaskStatus: "todo",
			expectedPriority:   "medium",
		},
		{
			name:               "assigned user cannot change priority",
			role:               store.RoleUser,
			isAssigned:         true,
			requestBody:        `{"priority":"high"}`,
			expectedStatus:     http.StatusForbidden,
			expectedTitle:      "Test task",
			expectedTaskStatus: "todo",
			expectedPriority:   "medium",
		},
		{
			name:               "assigned user cannot change description",
			role:               store.RoleUser,
			isAssigned:         true,
			requestBody:        `{"description":"Updated description"}`,
			expectedStatus:     http.StatusForbidden,
			expectedTitle:      "Test task",
			expectedTaskStatus: "todo",
			expectedPriority:   "medium",
		},
		{
			name:               "assigned user cannot change due date",
			role:               store.RoleUser,
			isAssigned:         true,
			requestBody:        `{"due_date":"2027-01-01T00:00:00Z"}`,
			expectedStatus:     http.StatusForbidden,
			expectedTitle:      "Test task",
			expectedTaskStatus: "todo",
			expectedPriority:   "medium",
		},
		{
			name:               "assigned user cannot remove assignee",
			role:               store.RoleUser,
			isAssigned:         true,
			requestBody:        `{"assigned_to_user_id":null}`,
			expectedStatus:     http.StatusForbidden,
			expectedTitle:      "Test task",
			expectedTaskStatus: "todo",
			expectedPriority:   "medium",
		},
		{
			name:               "assigned user cannot update status and priority",
			role:               store.RoleUser,
			isAssigned:         true,
			requestBody:        `{"status":"done","priority":"high"}`,
			expectedStatus:     http.StatusForbidden,
			expectedTitle:      "Test task",
			expectedTaskStatus: "todo",
			expectedPriority:   "medium",
		},
		{
			name:               "unrelated user cannot change status",
			role:               store.RoleUser,
			requestBody:        `{"status":"done"}`,
			expectedStatus:     http.StatusForbidden,
			expectedTitle:      "Test task",
			expectedTaskStatus: "todo",
			expectedPriority:   "medium",
		},
		{
			name:               "unrelated user cannot edit task",
			role:               store.RoleUser,
			requestBody:        `{"title":"Updated task"}`,
			expectedStatus:     http.StatusForbidden,
			expectedTitle:      "Test task",
			expectedTaskStatus: "todo",
			expectedPriority:   "medium",
		},
		{
			name:               "unauthenticated user cannot update task",
			role:               store.RoleUser,
			isCreator:          true,
			unauthenticated:    true,
			requestBody:        `{"status":"done"}`,
			expectedStatus:     http.StatusUnauthorized,
			expectedTitle:      "Test task",
			expectedTaskStatus: "todo",
			expectedPriority:   "medium",
		},
		{
			name:                "task does not exist",
			role:                store.RoleUser,
			isCreator:           true,
			deleteBeforeRequest: true,
			requestBody:         `{"status":"done"}`,
			expectedStatus:      http.StatusNotFound,
		},
		{
			name:               "invalid task ID",
			role:               store.RoleUser,
			isCreator:          true,
			invalidTaskID:      "abc",
			requestBody:        `{"status":"done"}`,
			expectedStatus:     http.StatusBadRequest,
			expectedTitle:      "Test task",
			expectedTaskStatus: "todo",
			expectedPriority:   "medium",
		},
		{
			name:               "negative task ID",
			role:               store.RoleUser,
			isCreator:          true,
			invalidTaskID:      "-1",
			requestBody:        `{"status":"done"}`,
			expectedStatus:     http.StatusBadRequest,
			expectedTitle:      "Test task",
			expectedTaskStatus: "todo",
			expectedPriority:   "medium",
		},
		{
			name:               "zero task ID",
			role:               store.RoleUser,
			isCreator:          true,
			invalidTaskID:      "0",
			requestBody:        `{"status":"done"}`,
			expectedStatus:     http.StatusBadRequest,
			expectedTitle:      "Test task",
			expectedTaskStatus: "todo",
			expectedPriority:   "medium",
		},
		{
			name:               "empty JSON object",
			role:               store.RoleUser,
			isCreator:          true,
			requestBody:        `{}`,
			expectedStatus:     http.StatusBadRequest,
			expectedTitle:      "Test task",
			expectedTaskStatus: "todo",
			expectedPriority:   "medium",
		},
		{
			name:               "empty request body",
			role:               store.RoleUser,
			isCreator:          true,
			requestBody:        "",
			expectedStatus:     http.StatusBadRequest,
			expectedTitle:      "Test task",
			expectedTaskStatus: "todo",
			expectedPriority:   "medium",
		},
		{
			name:               "invalid JSON body",
			role:               store.RoleUser,
			isCreator:          true,
			requestBody:        `{"status":`,
			expectedStatus:     http.StatusBadRequest,
			expectedTitle:      "Test task",
			expectedTaskStatus: "todo",
			expectedPriority:   "medium",
		},
		{
			name:               "unknown field in request body",
			role:               store.RoleUser,
			isCreator:          true,
			requestBody:        `{"unknown":"value"}`,
			expectedStatus:     http.StatusBadRequest,
			expectedTitle:      "Test task",
			expectedTaskStatus: "todo",
			expectedPriority:   "medium",
		},
		{
			name:               "invalid task status",
			role:               store.RoleUser,
			isCreator:          true,
			requestBody:        `{"status":"invalid"}`,
			expectedStatus:     http.StatusBadRequest,
			expectedTitle:      "Test task",
			expectedTaskStatus: "todo",
			expectedPriority:   "medium",
		},
		{
			name:               "null task status",
			role:               store.RoleUser,
			isCreator:          true,
			requestBody:        `{"status":null}`,
			expectedStatus:     http.StatusBadRequest,
			expectedTitle:      "Test task",
			expectedTaskStatus: "todo",
			expectedPriority:   "medium",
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

			if tc.isAssigned {
				testutil.AssignUserToTestTask(ctx, t, db, taskID, userID)
			}

			requestTaskID := strconv.FormatInt(taskID, 10)
			if tc.invalidTaskID != "" {
				requestTaskID = tc.invalidTaskID
			}

			requestUserID := &userID
			if tc.unauthenticated {
				requestUserID = nil
			}

			recorder := executeUpdateTaskRequest(
				ctx, db, requestUserID, requestTaskID, tc.requestBody,
			)

			if recorder.Code != tc.expectedStatus {
				t.Fatalf("expected status %d, got %d", tc.expectedStatus, recorder.Code)
			}

			const dmlGetTaskById = `SELECT * FROM tasks WHERE id = $1;`
			var task store.Task
			err := db.GetContext(ctx, &task, dmlGetTaskById, taskID)
			if tc.deleteBeforeRequest {
				if !errors.Is(err, sql.ErrNoRows) {
					t.Fatalf("expected sql.ErrNoRows, got %v", err)
				}

				return
			}

			if err != nil {
				t.Fatalf("failed to fetch task: %v", err)
			}

			if task.Title != tc.expectedTitle {
				t.Errorf("expected title %q, got %q",
					tc.expectedTitle, task.Title)
			}

			if task.Status != tc.expectedTaskStatus {
				t.Errorf("expected task status %q, got %q",
					tc.expectedTaskStatus, task.Status)
			}

			if task.Priority != tc.expectedPriority {
				t.Errorf("expected priority %q, got %q",
					tc.expectedPriority, task.Priority)
			}

			if task.Description == nil || *task.Description != "Test description" {
				t.Errorf("unexpected task description")
			}

			if task.DueDate != nil {
				t.Errorf("expected due date to be nil, got %v", task.DueDate)
			}

			if tc.isAssigned {
				if task.AssignedToUserId == nil || *task.AssignedToUserId != userID {
					t.Errorf("expected task to be assigned to user %d", userID)
				}
			} else {
				if task.AssignedToUserId != nil {
					t.Errorf("expected task to be unassigned")
				}
			}
		})
	}
}
