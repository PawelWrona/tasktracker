import type { Task } from "../api/tasks"
import { TASK_STATUSES_DETAILED } from "../constants/taskConstants"
import TaskCard from "./TaskCard"
import { ClipboardList } from "lucide-react"

type TaskDashboardProps = {
    tasks: Task[]
    fetchingError: string
}

export default function TaskDashboard({
    tasks,
    fetchingError
}: TaskDashboardProps) {
    return (
        <div className="flex h-full min-h-0 min-w-0 flex-col pb-3">
            {fetchingError && (
                <p className="mb-4 text-danger">
                    {fetchingError}
                </p>
            )}

            <div className="task-scrollbar min-h-0 min-w-0 w-full flex-1 overflow-x-auto px-3">
                <div className="mx-auto grid h-full w-max grid-flow-col auto-cols-[320px] gap-4 pb-4">
                    {TASK_STATUSES_DETAILED.map(column => {
                        const filteredTasks = tasks.filter(
                            t => t.status === column.status
                        )

                        return (
                            <div
                                key={column.status}
                                className="flex h-full min-h-0 min-w-0 flex-col rounded-xl bg-surface-muted p-4"
                            >
                                <h2 className="mb-4 shrink-0 text-base font-bold text-text-muted">
                                    {column.title}

                                    <span className="ml-2 text-sm font-normal text-text-subtle">
                                        ({filteredTasks.length})
                                    </span>
                                </h2>

                                <div className="task-scrollbar min-h-0 flex-1 space-y-4 overflow-y-auto p-1">
                                    {filteredTasks.length > 0
                                        ? filteredTasks.map(t => (
                                            <TaskCard
                                                key={t.id}
                                                taskData={t}
                                            />
                                        ))
                                        : (
                                            <div className="flex flex-col items-center justify-center rounded-xl px-4 py-8 text-center">
                                                <div className="mb-1 flex h-12 w-12 items-center justify-center">
                                                    <ClipboardList
                                                        size={24}
                                                        strokeWidth={1.5}
                                                        className="text-text-subtle"
                                                    />
                                                </div>

                                                <p className="text-sm font-medium text-text-secondary">
                                                    No tasks yet
                                                </p>
                                            </div>
                                        )
                                    }
                                </div>
                            </div>
                        )
                    })}
                </div>
            </div>
        </div>
    )
}