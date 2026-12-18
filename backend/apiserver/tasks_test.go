package apiserver

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"tasktracker/store"
	"tasktracker/testutil"
	"testing"
)

func TestDeleteTaskHandler(t *testing.T) {
	t.Run("admin deletes task they created", func(t *testing.T) {
		db := testutil.SetupTestDB(t)

		ctx := context.Background()

		//prepare user
		userID := testutil.CreateTestUserWithRole(ctx, t, db, string(store.RoleAdmin))
		testutil.CleanupTestUser(t, db, userID)

		//prepare task create by user
		taskID := testutil.CreateTestTask(ctx, t, db, userID)
		testutil.CleanupTestTask(t, db, taskID)

		req := httptest.NewRequest("DELETE", fmt.Sprintf("/tasks/%d", taskID), nil)
		req.SetPathValue("task_id", strconv.FormatInt(taskID, 10))
		reqCtx := context.WithValue(ctx, userIdKey, userID)
		req = req.WithContext(reqCtx)

		recorder := httptest.NewRecorder()

		testStore := store.Store{
			Tasks: store.NewTaskStore(db),
			Users: store.NewUserStore(db),
		}
		apiserver := &ApiServer{store: &testStore}
		apiserver.DeleteTaskHandler(recorder, req)

		expectedStatus := http.StatusNoContent
		if recorder.Code != expectedStatus {
			t.Fatalf("expected status %d, got %d", expectedStatus, recorder.Code)
		}

		const dmlGetTaskById = `SELECT * FROM tasks WHERE id = $1;`
		var task store.Task
		err := db.GetContext(ctx, &task, dmlGetTaskById, taskID)
		if !errors.Is(err, sql.ErrNoRows) {
			t.Fatalf("expected sql.ErrNoRows, got %v", err)
		}
	})
}
