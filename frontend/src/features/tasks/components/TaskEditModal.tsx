import { X, Trash } from "lucide-react"
import { createPortal } from "react-dom";
import { useUsers } from "../../users/hooks/useUsers";
import { useEffect, useRef, useState } from "react";
import { useForm, type SubmitHandler } from "react-hook-form";
import { type TaskFormValues } from "../types/taskForm";
import { deleteTask, updateTask, type Task, type UpdateTaskRequest } from "../api/tasks";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { ApiError } from "../../../shared/api/api";
import { useNavigate } from "react-router";
import {TASK_PRIORITIES, TASK_PRIORITIES_DETAILED, TASK_STATUSES, TASK_STATUSES_DETAILED } from "../constants/taskConstants";
import { useCurrentUser } from "../../users/hooks/useCurrentUser";
import ConfirmationModal from "../../../shared/components/ConfirmationModal";
import { canChangeTaskStatus, canDeleteTask, canEditTask } from "../permissions/taskPermissions";

type TaskEditModalProps = {
    taskData: Task,
    onClose: () => void,
    tasksQueryKey: string,
}

const apiFieldToFormField = {
    title: "title",
    description: "description",
    assigned_to_user_id: "assignedToUserId",
    due_date: "dueDate",
    status: "status",
    priority: "priority"
} as const satisfies Record<string, keyof TaskFormValues>

export default function TaskEditModal({ taskData, onClose, tasksQueryKey }: TaskEditModalProps) {
    const navigate = useNavigate()

    const queryClient = useQueryClient()
    const editTaskMutation = useMutation({
        mutationFn: updateTask,
        onSuccess: async () => {
            await queryClient.invalidateQueries({ queryKey: [tasksQueryKey] })
        }
    })
    const deleteTaskMutation = useMutation({
        mutationFn: deleteTask,
        onSuccess: async () => {
            await queryClient.invalidateQueries({ queryKey: [tasksQueryKey] })
        }
    })

    const { data: users = [], isPending, isError } = useUsers()

    const { data: currentUser } = useCurrentUser()
    const canDelete = canDeleteTask(currentUser, taskData)
    const canEdit = canEditTask(currentUser, taskData)
    const canChangeStatus = canChangeTaskStatus(currentUser, taskData)

    const [isConfirmationOpen, setIsConfirmationOpen] = useState(false)

    const modalRef = useRef<HTMLDialogElement>(null)

    useEffect(() => {
        const modal = modalRef.current

        if (!modal) return

        modal.showModal()

        return () => modal.close()
    }, [])

    const today = new Date()
    today.setHours(0, 0, 0, 0)
    const dueDate = taskData.due_date ? new Date(taskData.due_date) : null
    const isOverdue = (
        dueDate !== null &&
        !Number.isNaN(dueDate.getTime()) &&
        dueDate < today &&
        taskData.status !== "done"
    )

    const {
        register,
        handleSubmit,
        setError,
        clearErrors,
        formState: { errors, isSubmitting }
    } = useForm<TaskFormValues>({
        defaultValues: {
            title: taskData.title,
            description: taskData.description ?? "",
            assignedToUserId: taskData.assigned_to_user_id ?? null,
            dueDate: taskData.due_date ? taskData.due_date.slice(0, 10) : "",
            status: taskData.status,
            priority: taskData.priority
        },
        mode: "onBlur"
    })

    const onSubmit: SubmitHandler<TaskFormValues> = async (data) => {
        clearErrors("root")

        let payload: UpdateTaskRequest

        if (canEdit) {
            payload = {
                title: data.title.trim(),
                description: data.description.trim(),
                assigned_to_user_id: data.assignedToUserId ?? null,
                due_date: data.dueDate
                    ? new Date(`${data.dueDate}T00:00:00`).toISOString()
                    : null,
                status: data.status,
                priority: data.priority
            }
        } else if (canChangeStatus) {
            payload = { status: data.status }
        } else {
            setError("root.serverError", {
                type: "manual",
                message: "You don't have permissions to do this action."
            })

            return
        }

        try {
            await editTaskMutation.mutateAsync({request: payload, taskId: taskData.id})
            onClose()
        } catch(err) {
            if (err instanceof ApiError) {
                if (err.status === 401) {
                    navigate("/login", { replace: true })
                    return
                }

                if (err.status === 403) {
                    setError("root.serverError", {
                        type: "server",
                        message: "You don't have permissions to do this action."
                    })

                    return
                }

                if (err.fieldErrors) {
                    let hasFieldError = false

                    for(const [apiField, message] of Object.entries(err.fieldErrors)) {
                        if (apiField in apiFieldToFormField) {
                            const field = apiFieldToFormField[apiField as keyof typeof apiFieldToFormField]

                            setError(field, { type: "server", message })

                            hasFieldError = true
                        }
                    }

                    if(hasFieldError) return
                }
            }

            console.error("Failed to update task:", err)

            setError("root.serverError", {
                type: "server",
                message: "Something went wrong. Please try again."
            })
        }
    }

    async function handleTaskDelete() {
        if (canDelete) {
            clearErrors("root")

            try {
                await deleteTaskMutation.mutateAsync(taskData.id)
                onClose()
            } catch(err) {
                if (err instanceof ApiError) {
                    if (err.status === 401) {
                        navigate("/login", { replace: true })
                        return
                    }

                     if (err.status === 403) {
                        setError("root.serverError", {
                            type: "server",
                            message: "You don't have permissions to do this action."
                        })

                        return
                    }
                }

                console.error("Failed to delete task:", err)

                setError("root.serverError", {
                    type: "server",
                    message: "Something went wrong. Please try again."
                })
            }
        }
    }

    const inputClass = `
        w-full min-w-0 rounded-lg border bg-surface px-3 py-2
        text-sm text-foreground outline-none transition-colors
        placeholder:text-text-subtle
    `

    const normalInputClass = `
        border-border focus:border-primary focus:ring-2 focus:ring-primary/20
    `

    const errorInputClass = `
        border-danger focus:border-danger focus:ring-2 focus:ring-danger/20
    `

    const labelClass = "mb-1.5 block text-sm font-medium text-text-secondary"

    return createPortal(
        <>
            <dialog 
                className="fixed inset-0 m-auto h-screen w-screen max-h-none max-w-none bg-transparent p-4 backdrop:bg-black/50"
                ref={modalRef}
                onClose={onClose}
                aria-labelledby="edit-task-title"
            >
                <div 
                    className="flex min-h-full items-center justify-center"
                    onMouseDown={e => {
                        if (e.target === e.currentTarget) {
                            onClose()
                        }
                    }}    
                >
                    <div className="w-full max-w-xl rounded-xl bg-surface p-6 shadow-xl">
                        <div className="mb-5 flex items-center justify-between">
                            <h2
                                id="edit-task-title"
                                className="text-xl font-semibold text-foreground"
                            >
                                Edit task
                            </h2>

                            <button
                                type="button"
                                onClick={onClose}
                                aria-label="Close modal"
                                className="cursor-pointer rounded-lg p-2 text-text-muted hover:bg-surface-hover"
                            >
                                <X size={20} />
                            </button>
                        </div>

                        <form onSubmit={handleSubmit(onSubmit)} noValidate className="space-y-4">
                            {/* title */}
                            <div>
                                <label htmlFor="task-title" className={labelClass}>
                                    Title <span className="text-danger">*</span>
                                </label>
                                <input 
                                    id="task-title"
                                    type="text" 
                                    aria-required="true"
                                    aria-invalid={!!errors.title}
                                    readOnly={!canEdit}
                                    className={`${inputClass} ${
                                        errors.title ? errorInputClass : normalInputClass
                                    } read-only:bg-surface-muted read-only:cursor-default`}
                                    { ...register("title", {
                                        required: true,
                                        validate: value => value.trim().length > 0,
                                        maxLength: 255
                                    }) }
                                />
                            </div>

                            {/* description */}
                            <div>
                                <label htmlFor="task-description" className={labelClass}>Description</label>
                                <textarea 
                                    id="task-description"
                                    rows={10}
                                    readOnly={!canEdit}
                                    className={`${inputClass} ${errors.description ? errorInputClass : normalInputClass} resize-y read-only:bg-surface-muted read-only:cursor-default`}
                                    { ...register("description") }
                                />
                            </div>

                            <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
                                {/* assigned to */}
                                <div>
                                    <label htmlFor="task-assignee" className={labelClass}>Assigned to</label>
                                    <select 
                                        id="task-assignee"
                                        disabled={!canEdit || isPending || isError}
                                        aria-invalid={!!errors.assignedToUserId}
                                        className={`
                                            ${inputClass}
                                            ${errors.assignedToUserId
                                                ? errorInputClass
                                                : normalInputClass}
                                            disabled:bg-surface-muted
                                            disabled:opacity-60 disabled:cursor-not-allowed
                                        `}
                                        { ...register("assignedToUserId", {
                                            setValueAs: value => (value === "" || value === null ? null : Number(value))
                                        }) }
                                    >
                                        <option value="">
                                            {isPending ? "Loading users..." : "Unassigned"}
                                        </option>

                                        {!isPending && !isError && users.map(user => (
                                            <option key={user.id} value={user.id}>
                                                {user.name}
                                            </option>
                                        ))}
                                    </select>
                                </div>

                                {/* Due date */}
                                <div>
                                    <label htmlFor="task-due-date" className={labelClass}>Due date</label>
                                    <input
                                        id="task-due-date"
                                        type="date"
                                        readOnly={!canEdit}
                                        className={`
                                            ${inputClass} 
                                            ${errors.dueDate ? errorInputClass : normalInputClass}
                                            ${isOverdue ? "shadow-[0_0_12px_2px] shadow-danger/20" : ""}
                                            read-only:bg-surface-muted read-only:cursor-default
                                        `}
                                        { ...register("dueDate") }
                                    />
                                </div>

                                {/* Status */}
                                <div>
                                    <label htmlFor="task-status" className={labelClass}>Status</label>
                                    <select
                                        id="task-status"
                                        disabled={!canChangeStatus}
                                        className={`${inputClass} ${errors.status ? errorInputClass : normalInputClass} disabled:opacity-60 disabled:cursor-not-allowed`}
                                        { ...register("status", { 
                                            required: true,
                                            validate: value => (TASK_STATUSES.includes(value))
                                        }) }
                                    >
                                        {TASK_STATUSES_DETAILED.map(col => (
                                            <option value={col.status} key={col.status}>{col.label}</option>
                                        ))}
                                    </select>
                                </div>

                                {/* Priority */}
                                <div>
                                    <label htmlFor="task-priority" className={labelClass}>Priority</label>
                                    <select
                                        id="task-priority"
                                        disabled={!canEdit}
                                        className={`${inputClass} ${errors.priority ? errorInputClass : normalInputClass} disabled:opacity-60 disabled:cursor-not-allowed`}
                                        { ...register("priority", { 
                                            required: true,
                                            validate: value => (TASK_PRIORITIES.includes(value))
                                        }) }
                                    >
                                        {TASK_PRIORITIES_DETAILED.map(col => (
                                            <option value={col.status} key={col.status}>{col.label}</option>
                                        ))}
                                    </select>
                                </div>
                            </div>

                            {errors.root?.serverError && (
                                <p role="alert" className="text-sm text-danger">
                                    {errors.root.serverError.message}
                                </p>
                            )}

                            {!canEdit && (
                                <p className="text-sm text-text-muted">
                                    {canChangeStatus
                                        ? "You can only change the status of this task."
                                        : "You have read-only access to this task."}
                                </p>
                            )}

                            <div className="flex justify-between gap-3 border-t border-border-subtle pt-5">
                                { canDelete && (
                                    <div>
                                        <button 
                                            type="button"
                                            onClick={() => setIsConfirmationOpen(true)}
                                            disabled={deleteTaskMutation.isPending || isSubmitting}
                                            className="flex items-center gap-1 cursor-pointer rounded-lg border border-danger px-4 py-2 text-sm text-danger hover:bg-danger/10 disabled:opacity-60 disabled:cursor-not-allowed"
                                        >
                                            <Trash size={16} />
                                            {deleteTaskMutation.isPending ? "Deleting..." : "Delete task"}
                                        </button>
                                    </div>
                                ) }
                                <div className="ml-auto flex gap-3">
                                    <button
                                        type="button"
                                        onClick={onClose}
                                        className="cursor-pointer rounded-lg border border-border px-4 py-2 text-sm text-text-secondary hover:bg-surface-hover"
                                    >
                                        Cancel
                                    </button>

                                    { canChangeStatus && (
                                        <button
                                            type="submit"
                                            className="flex cursor-pointer items-center gap-2 rounded-lg bg-primary px-4 py-2 text-sm font-medium text-primary-foreground transition-colors hover:bg-primary-hover disabled:cursor-not-allowed disabled:opacity-60 disabled:opacity-60 disabled:cursor-not-allowed"
                                            disabled={isSubmitting || deleteTaskMutation.isPending}
                                        >
                                            {isSubmitting ? "Submitting..." : "Submit"}
                                        </button>
                                    )}
                                </div>
                            </div>

                        </form>
                    </div>
                </div>
            </dialog>
            {isConfirmationOpen && (
                <ConfirmationModal
                    title="Delete task"
                    message={`Are you sure you want to delete "${taskData.title}"? This action cannot be undone.`}
                    confirmLabel="Delete task"
                    variant="danger"
                    onCancel={() => setIsConfirmationOpen(false)}
                    onConfirm={() => {
                        setIsConfirmationOpen(false)
                        void handleTaskDelete()
                    }}
                />
            )}
        </>,
        document.body
    )
}