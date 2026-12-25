package testutil

import (
	"context"
	"testing"

	"github.com/jmoiron/sqlx"
)

func CreateTestTask(ctx context.Context, t *testing.T, db *sqlx.DB, createdByUserId int64) int64 {
	t.Helper()

	const dml = `
        INSERT INTO tasks (
            created_by_user_id,
            title,
            description,
            status,
            priority
        )
        VALUES ($1, $2, $3, $4, $5)
        RETURNING id;
    `

	var taskId int64

	err := db.GetContext(
		ctx,
		&taskId,
		dml,
		createdByUserId,
		"Test task",
		"Test description",
		"todo",
		"medium",
	)
	if err != nil {
		t.Fatalf("failed to create test task: %v", err)
	}

	return taskId
}

func CleanupTestTask(t *testing.T, db *sqlx.DB, taskId int64) {
	t.Helper()

	t.Cleanup(func() {
		const dml = `DELETE FROM tasks WHERE id = $1;`

		_, err := db.ExecContext(context.Background(), dml, taskId)
		if err != nil {
			t.Errorf("failed to delete test task: %v", err)
		}
	})
}

func AssignUserToTestTask(ctx context.Context, t *testing.T, db *sqlx.DB, taskID int64, assignedUserID int64) {
	t.Helper()

	const dml = `UPDATE tasks SET assigned_to_user_id = $1 WHERE id = $2;`

	_, err := db.ExecContext(ctx, dml, assignedUserID, taskID)
	if err != nil {
		t.Fatalf("failed to update assigned_to_user_id field for task %d: %v", taskID, err)
	}
}
