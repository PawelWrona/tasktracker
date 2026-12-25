import type { CurrentUser } from "../../users/api/users";
import type { Task } from "../api/tasks";

export function canDeleteTask(user: Pick<CurrentUser, "id" | "role"> | undefined, task: Task): boolean {
    if (!user) return false

    return user.role === "admin" || task.created_by_user_id === user.id
}

export function canEditTask(user: Pick<CurrentUser, "id" | "role"> | undefined, task: Task): boolean {
    if (!user) return false

    return user.role === "admin" || task.created_by_user_id === user.id
}

export function canChangeTaskStatus(user: Pick<CurrentUser, "id" | "role"> | undefined, task: Task): boolean {
    if (!user) return false

    const isAssigned = task.assigned_to_user_id === user.id

    return isAssigned || canEditTask(user, task)
}