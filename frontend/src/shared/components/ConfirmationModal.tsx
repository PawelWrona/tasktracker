import { useEffect, useId, useRef } from "react"
import { createPortal } from "react-dom"
import { TriangleAlert } from "lucide-react"

type ConfirmationModalProps = {
    title: string
    message: string
    confirmLabel?: string
    cancelLabel?: string
    variant?: "default" | "danger"
    onConfirm: () => void
    onCancel: () => void
}

export default function ConfirmationModal({
    title,
    message,
    confirmLabel = "Confirm",
    cancelLabel = "Cancel",
    variant = "default",
    onConfirm,
    onCancel
}: ConfirmationModalProps) {
    const modalRef = useRef<HTMLDialogElement>(null)
    const titleId = useId()
    const messageId = useId()

    useEffect(() => {
        const modal = modalRef.current
        if (!modal) return

        modal.showModal()

        return () => modal.close()
    }, [])

    const confirmButtonClass = variant === "danger"
        ? "bg-danger text-slate-950 hover:brightness-90"
        : "bg-primary text-primary-foreground hover:bg-primary-hover"

    return createPortal(
        <dialog
            ref={modalRef}
            aria-labelledby={titleId}
            aria-describedby={messageId}
            onCancel={event => {
                event.preventDefault()
                onCancel()
            }}
            className="fixed inset-0 m-auto w-full max-w-md rounded-xl bg-surface p-6 text-foreground shadow-xl backdrop:bg-black/50"
        >
            <div className="mb-4 flex items-center gap-3">
                {variant === "danger" && (
                    <div className="rounded-full bg-danger/10 p-3 text-danger">
                        <TriangleAlert size={24} />
                    </div>
                )}

                <h2
                    id={titleId}
                    className="text-xl font-semibold"
                >
                    {title}
                </h2>
            </div>

            <p
                id={messageId}
                className="text-sm text-text-secondary"
            >
                {message}
            </p>

            <div className="mt-6 flex justify-end gap-3 border-t border-border-subtle pt-5">
                <button
                    type="button"
                    onClick={onCancel}
                    className="cursor-pointer rounded-lg border border-border px-4 py-2 text-sm text-text-secondary hover:bg-surface-hover"
                >
                    {cancelLabel}
                </button>

                <button
                    type="button"
                    onClick={onConfirm}
                    className={`cursor-pointer rounded-lg px-4 py-2 text-sm font-medium transition-colors ${confirmButtonClass}`}
                >
                    {confirmLabel}
                </button>
            </div>
        </dialog>,
        document.body
    )
}