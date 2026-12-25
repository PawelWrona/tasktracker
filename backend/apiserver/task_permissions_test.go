package apiserver

import (
	"tasktracker/store"
	"testing"
)

func TestCanEditTask(t *testing.T) {
	assignedUserID := int64(2)

	testCases := []struct {
		name     string
		role     store.UserRole
		userID   int64
		task     store.Task
		expected bool
	}{
		{
			name:   "assigned user can't edit task",
			role:   store.RoleUser,
			userID: 2,
			task: store.Task{
				CreatedByUserId:  3,
				AssignedToUserId: &assignedUserID,
			},
			expected: false,
		},
		{
			name:   "unrelated user cannot edit task",
			role:   store.RoleUser,
			userID: 4,
			task: store.Task{
				CreatedByUserId:  3,
				AssignedToUserId: &assignedUserID,
			},
			expected: false,
		},
		{
			name:   "creator can edit task",
			role:   store.RoleUser,
			userID: 3,
			task: store.Task{
				CreatedByUserId:  3,
				AssignedToUserId: &assignedUserID,
			},
			expected: true,
		},
		{
			name:   "admin can edit task",
			role:   store.RoleAdmin,
			userID: 4,
			task: store.Task{
				CreatedByUserId:  2,
				AssignedToUserId: &assignedUserID,
			},
			expected: true,
		},
		{
			name:   "creator can edit unassigned task",
			role:   store.RoleUser,
			userID: 3,
			task: store.Task{
				CreatedByUserId:  3,
				AssignedToUserId: nil,
			},
			expected: true,
		},
		{
			name:   "unrelated user cannot edit unassigned task",
			role:   store.RoleUser,
			userID: 4,
			task: store.Task{
				CreatedByUserId:  3,
				AssignedToUserId: nil,
			},
			expected: false,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result := CanEditTask(tc.role, tc.userID, tc.task)

			if result != tc.expected {
				t.Errorf("expected %t, got %t", tc.expected, result)
			}
		})
	}
}

func TestCanChangeTaskStatus(t *testing.T) {
	assignedUserID := int64(2)

	testCases := []struct {
		name     string
		role     store.UserRole
		userID   int64
		task     store.Task
		expected bool
	}{
		{
			name:   "assigned user can edit task status",
			role:   store.RoleUser,
			userID: 2,
			task: store.Task{
				CreatedByUserId:  3,
				AssignedToUserId: &assignedUserID,
			},
			expected: true,
		},
		{
			name:   "unrelated user cannot edit task status",
			role:   store.RoleUser,
			userID: 4,
			task: store.Task{
				CreatedByUserId:  3,
				AssignedToUserId: &assignedUserID,
			},
			expected: false,
		},
		{
			name:   "creator can edit task status",
			role:   store.RoleUser,
			userID: 3,
			task: store.Task{
				CreatedByUserId:  3,
				AssignedToUserId: &assignedUserID,
			},
			expected: true,
		},
		{
			name:   "admin can edit task status",
			role:   store.RoleAdmin,
			userID: 4,
			task: store.Task{
				CreatedByUserId:  2,
				AssignedToUserId: &assignedUserID,
			},
			expected: true,
		},
		{
			name:   "creator can edit unassigned task status",
			role:   store.RoleUser,
			userID: 3,
			task: store.Task{
				CreatedByUserId:  3,
				AssignedToUserId: nil,
			},
			expected: true,
		},
		{
			name:   "unrelated user cannot edit unassigned task status",
			role:   store.RoleUser,
			userID: 4,
			task: store.Task{
				CreatedByUserId:  3,
				AssignedToUserId: nil,
			},
			expected: false,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result := CanChangeTaskStatus(tc.role, tc.userID, tc.task)

			if result != tc.expected {
				t.Errorf("expected %t, got %t", tc.expected, result)
			}
		})
	}
}

func TestCanDeleteTask(t *testing.T) {
	assignedUserID := int64(2)

	testCases := []struct {
		name     string
		role     store.UserRole
		userID   int64
		task     store.Task
		expected bool
	}{
		{
			name:   "assigned user can't delete task",
			role:   store.RoleUser,
			userID: 2,
			task: store.Task{
				CreatedByUserId:  3,
				AssignedToUserId: &assignedUserID,
			},
			expected: false,
		},
		{
			name:   "unrelated user cannot delete task",
			role:   store.RoleUser,
			userID: 4,
			task: store.Task{
				CreatedByUserId:  3,
				AssignedToUserId: &assignedUserID,
			},
			expected: false,
		},
		{
			name:   "creator can delete task",
			role:   store.RoleUser,
			userID: 3,
			task: store.Task{
				CreatedByUserId:  3,
				AssignedToUserId: &assignedUserID,
			},
			expected: true,
		},
		{
			name:   "admin can delete task",
			role:   store.RoleAdmin,
			userID: 4,
			task: store.Task{
				CreatedByUserId:  2,
				AssignedToUserId: &assignedUserID,
			},
			expected: true,
		},
		{
			name:   "creator can delete unassigned task",
			role:   store.RoleUser,
			userID: 3,
			task: store.Task{
				CreatedByUserId:  3,
				AssignedToUserId: nil,
			},
			expected: true,
		},
		{
			name:   "unrelated user cannot delete unassigned task",
			role:   store.RoleUser,
			userID: 4,
			task: store.Task{
				CreatedByUserId:  3,
				AssignedToUserId: nil,
			},
			expected: false,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result := CanDeleteTask(tc.role, tc.userID, tc.task)

			if result != tc.expected {
				t.Errorf("expected %t, got %t", tc.expected, result)
			}
		})
	}
}
