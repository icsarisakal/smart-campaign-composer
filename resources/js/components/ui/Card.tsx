import type { ReactNode } from 'react';

export const cardClass = 'rounded-lg border border-line bg-surface shadow-xs';

// Card frames one section of a page: a title, an optional description and actions on
// the right. An id makes it a link target that clears the sticky bars.
export default function Card({
    id,
    title,
    titleExtra,
    description,
    actions,
    tone,
    className = '',
    children,
}: {
    id?: string;
    title?: ReactNode;
    titleExtra?: ReactNode;
    description?: ReactNode;
    actions?: ReactNode;
    tone?: 'ai' | 'warning';
    className?: string;
    children?: ReactNode;
}) {
    const toneClass =
        tone === 'ai'
            ? 'border-ai/30 bg-ai-soft'
            : tone === 'warning'
              ? 'border-warning/30 bg-warning-soft'
              : 'border-line bg-surface';

    return (
        <section
            id={id}
            className={`flex scroll-mt-24 flex-col gap-4 rounded-lg border p-5 shadow-xs sm:p-6 ${toneClass} ${className}`}
        >
            {(title || actions) && (
                <header className="flex flex-wrap items-start justify-between gap-3">
                    <div className="flex min-w-0 flex-col gap-1">
                        {title && (
                            <div className="flex flex-wrap items-center gap-2">
                                <h2 className="text-base font-semibold">{title}</h2>
                                {titleExtra}
                            </div>
                        )}
                        {description && <p className="text-sm text-ink-muted">{description}</p>}
                    </div>
                    {actions && <div className="flex flex-wrap items-center gap-2">{actions}</div>}
                </header>
            )}
            {children}
        </section>
    );
}
