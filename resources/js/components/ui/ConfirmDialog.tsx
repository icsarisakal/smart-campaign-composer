import { useEffect, useId, useRef, type ReactNode } from 'react';

import Button from './Button';

// ConfirmDialog asks before an action that is hard to undo. It uses the native
// dialog, so focus is trapped and Esc cancels without extra code.
export default function ConfirmDialog({
    open,
    title,
    children,
    confirmLabel,
    cancelLabel = 'Vazgeç',
    tone = 'danger',
    loading = false,
    onConfirm,
    onCancel,
}: {
    open: boolean;
    title: string;
    children?: ReactNode;
    confirmLabel: string;
    cancelLabel?: string;
    tone?: 'danger' | 'primary';
    loading?: boolean;
    onConfirm: () => void;
    onCancel: () => void;
}) {
    const dialog = useRef<HTMLDialogElement>(null);
    const cancel = useRef<HTMLButtonElement>(null);
    const titleId = useId();

    useEffect(() => {
        const element = dialog.current;
        if (!element) {
            return;
        }
        if (open && !element.open) {
            element.showModal();
            cancel.current?.focus();
        } else if (!open && element.open) {
            element.close();
        }
    }, [open]);

    return (
        <dialog
            ref={dialog}
            onCancel={(event) => {
                event.preventDefault();
                onCancel();
            }}
            onClick={(event) => {
                if (event.target === dialog.current) {
                    onCancel();
                }
            }}
            aria-labelledby={titleId}
            className="m-auto w-[min(28rem,calc(100%-2rem))] rounded-lg border border-line bg-surface p-0 text-ink shadow-lg"
        >
            <div className="flex flex-col gap-3 p-6">
                <h2 id={titleId} className="text-base font-semibold">
                    {title}
                </h2>
                {children && <div className="text-sm text-ink-muted">{children}</div>}
            </div>
            <div className="flex justify-end gap-2 border-t border-line bg-canvas px-6 py-4">
                <button
                    ref={cancel}
                    type="button"
                    onClick={onCancel}
                    className="inline-flex h-10 items-center rounded-md border border-line-strong bg-surface px-4 text-sm font-medium hover:bg-subtle"
                >
                    {cancelLabel}
                </button>
                <Button variant={tone} loading={loading} onClick={onConfirm}>
                    {confirmLabel}
                </Button>
            </div>
        </dialog>
    );
}
