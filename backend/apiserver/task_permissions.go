package apiserver

import "tasktracker/store"

func CanEditTask(role store.UserRole, userId int64, task store.Task) bool {
	return role == store.RoleAdmin || task.CreatedByUserId == userId
}

func CanChangeTaskStatus(role store.UserRole, userId int64, task store.Task) bool {
	isAssigned := task.AssignedToUserId != nil && *task.AssignedToUserId == userId

	return CanEditTask(role, userId, task) || isAssigned
}

func CanDeleteTask(role store.UserRole, userId int64, task store.Task) bool {
	return role == store.RoleAdmin || task.CreatedByUserId == userId
}
