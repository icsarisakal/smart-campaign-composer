import type { LucideIcon } from 'lucide-react';

// Stat is one headline figure: a label, the value in tabular figures and a note.
export default function Stat({
    label,
    value,
    note,
    icon: Icon,
    size = 'md',
}: {
    label: string;
    value: string;
    note?: string;
    icon?: LucideIcon;
    size?: 'md' | 'lg';
}) {
    return (
        <div className="flex flex-col gap-1 rounded-lg border border-line bg-surface px-4 py-3">
            <dt className="flex items-center gap-1.5 text-xs font-medium text-ink-muted">
                {Icon && <Icon aria-hidden className="size-3.5 text-ink-subtle" />}
                {label}
            </dt>
            <dd className={`font-semibold tracking-tight tabular-nums ${size === 'lg' ? 'text-2xl' : 'text-xl'}`}>
                {value}
            </dd>
            {note && <dd className="text-xs text-ink-subtle">{note}</dd>}
        </div>
    );
}
