import type { LucideIcon } from 'lucide-react';
import type { ReactNode } from 'react';

export default function EmptyState({
    icon: Icon,
    title,
    children,
    action,
}: {
    icon: LucideIcon;
    title: string;
    children?: ReactNode;
    action?: ReactNode;
}) {
    return (
        <div className="flex flex-col items-center gap-3 rounded-lg border border-dashed border-line-strong bg-surface px-6 py-12 text-center">
            <span className="flex size-11 items-center justify-center rounded-full bg-primary-soft text-primary">
                <Icon aria-hidden className="size-5" />
            </span>
            <div className="flex max-w-md flex-col gap-1">
                <p className="font-semibold">{title}</p>
                {children && <p className="text-sm text-ink-muted">{children}</p>}
            </div>
            {action}
        </div>
    );
}
