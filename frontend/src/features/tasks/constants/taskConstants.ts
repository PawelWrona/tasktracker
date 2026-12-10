export const TASK_STATUSES = [
    "todo",
    "in_progress",
    "in_review",
    "done",
] as const

export const TASK_PRIORITIES = [
    "low",
    "medium",
    "high",
] as const

export const TASK_COLUMNS = [
    { title: "TO DO", status: "todo" },
    { title: "IN PROGRESS", status: "in_progress" },
    { title: "IN REVIEW", status: "in_review" },
    { title: "DONE", status: "done" }
] as const satisfies readonly {
    title: string
    status: TaskStatus
}[]

export type TaskStatus = typeof TASK_STATUSES[number]
export type TaskPriority = typeof TASK_PRIORITIES[number]