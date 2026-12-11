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

export const TASK_STATUSES_DETAILED = [
    { title: "TO DO", status: "todo", label: "To do" },
    { title: "IN PROGRESS", status: "in_progress", label: "In progress" },
    { title: "IN REVIEW", status: "in_review", label: "In review" },
    { title: "DONE", status: "done", label: "Done" }
] as const satisfies readonly {
    title: string
    status: TaskStatus
    label: string
}[]

export const TASK_PRIORITIES_DETAILED = [
    { title: "LOW", status: "low", label: "Low" },
    { title: "MEDIUM", status: "medium", label: "Medium" },
    { title: "HIGH", status: "high", label: "High" }
] as const satisfies readonly {
    title: string
    status: TaskPriority
    label: string
}[]

export type TaskStatus = typeof TASK_STATUSES[number]
export type TaskPriority = typeof TASK_PRIORITIES[number]