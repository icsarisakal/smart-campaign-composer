import { cloneElement, isValidElement, type ReactElement, type ReactNode } from 'react';

export const inputClass =
    'w-full rounded-md border border-line-strong bg-surface px-3 py-2 text-sm text-ink shadow-xs transition-colors duration-150 placeholder:text-ink-subtle hover:border-ink-subtle focus-visible:border-primary aria-invalid:border-danger';

export const monoInputClass = `${inputClass} font-mono text-xs leading-relaxed`;

// Field gives a control a visible label, a hint and its own error right below it.
// The error is tied to the control with aria-describedby and aria-invalid.
export default function Field({
    id,
    label,
    hint,
    error,
    required,
    className = '',
    children,
}: {
    id: string;
    label: ReactNode;
    hint?: ReactNode;
    error?: string;
    required?: boolean;
    className?: string;
    children: ReactElement<{ id?: string; 'aria-describedby'?: string; 'aria-invalid'?: boolean }>;
}) {
    const hintId = hint ? `${id}-hint` : undefined;
    const errorId = error ? `${id}-error` : undefined;
    const describedBy = [hintId, errorId].filter(Boolean).join(' ') || undefined;
    const control = isValidElement(children)
        ? cloneElement(children, { id, 'aria-describedby': describedBy, 'aria-invalid': error ? true : undefined })
        : children;

    return (
        <div className={`flex flex-col gap-1.5 ${className}`}>
            <label htmlFor={id} className="text-sm font-medium text-ink">
                {label}
                {required && (
                    <span aria-hidden className="ml-0.5 text-danger">
                        *
                    </span>
                )}
            </label>
            {control}
            {hint && (
                <p id={hintId} className="text-xs text-ink-subtle">
                    {hint}
                </p>
            )}
            <FieldError id={errorId} message={error} />
        </div>
    );
}

export function FieldError({ id, message }: { id?: string; message?: string }) {
    if (!message) {
        return null;
    }

    return (
        <p id={id} className="text-sm whitespace-pre-line text-danger-ink">
            {message}
        </p>
    );
}

// FormAlert shows the errors no single field owns, above the form.
export function FormAlert({ messages }: { messages: (string | undefined)[] }) {
    const shown = messages.filter((m): m is string => Boolean(m));
    if (shown.length === 0) {
        return null;
    }

    return (
        <div
            role="alert"
            className="rounded-md border border-danger/30 bg-danger-soft px-4 py-3 text-sm whitespace-pre-line text-danger-ink"
        >
            {shown.join('\n')}
        </div>
    );
}
