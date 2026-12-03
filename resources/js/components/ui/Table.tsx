import type { ReactNode } from 'react';

export const th = 'px-3 py-2.5 text-xs font-medium text-ink-muted first:pl-0 last:pr-0';
export const thNum = `${th} text-right`;
export const td = 'px-3 py-2.5 first:pl-0 last:pr-0';
export const tdNum = `${td} text-right tabular-nums`;

// Table scrolls sideways inside its own box on narrow screens, never the page.
export default function Table({
    head,
    children,
    className = '',
}: {
    head: ReactNode;
    children: ReactNode;
    className?: string;
}) {
    return (
        <div className={`-mx-1 overflow-x-auto px-1 ${className}`}>
            <table className="w-full text-left text-sm">
                <thead className="border-b border-line">
                    <tr>{head}</tr>
                </thead>
                <tbody className="divide-y divide-line">{children}</tbody>
            </table>
        </div>
    );
}
