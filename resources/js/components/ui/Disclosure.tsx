import { ChevronRight, type LucideIcon } from 'lucide-react';
import type { ReactNode } from 'react';

import { cardClass } from './Card';

// Disclosure folds secondary detail away behind a summary line with a chevron.
// As a card it frames a whole section; inline it folds a detail inside one.
export default function Disclosure({
    summary,
    meta,
    icon: Icon,
    card = false,
    className = '',
    children,
}: {
    summary: ReactNode;
    meta?: ReactNode;
    icon?: LucideIcon;
    card?: boolean;
    className?: string;
    children: ReactNode;
}) {
    return (
        <details className={`group ${card ? `${cardClass} p-5 sm:p-6` : 'text-sm'} ${className}`}>
            <summary
                className={`flex w-fit list-none items-center gap-2 rounded [&::-webkit-details-marker]:hidden ${
                    card ? 'font-semibold' : 'text-ink-muted hover:text-ink'
                }`}
            >
                <ChevronRight
                    aria-hidden
                    className="size-4 shrink-0 text-ink-subtle transition-transform duration-150 group-open:rotate-90"
                />
                {Icon && <Icon aria-hidden className="size-4 shrink-0 text-ink-subtle" />}
                {summary}
                {meta && <span className="font-normal text-ink-subtle">{meta}</span>}
            </summary>
            <div className={card ? 'mt-4' : 'mt-2'}>{children}</div>
        </details>
    );
}
