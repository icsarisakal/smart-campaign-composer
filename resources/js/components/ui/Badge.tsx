import type { LucideIcon } from 'lucide-react';
import type { ReactNode } from 'react';

export type Tone = 'neutral' | 'primary' | 'ai' | 'success' | 'warning' | 'danger' | 'info';

const tones: Record<Tone, string> = {
    neutral: 'bg-subtle text-ink-muted ring-line',
    primary: 'bg-primary-soft text-primary-ink ring-primary/20',
    ai: 'bg-ai-soft text-ai-ink ring-ai/20',
    success: 'bg-success-soft text-success-ink ring-success/20',
    warning: 'bg-warning-soft text-warning-ink ring-warning/25',
    danger: 'bg-danger-soft text-danger-ink ring-danger/20',
    info: 'bg-info-soft text-info-ink ring-info/20',
};

// Badge always pairs its colour with text, and with an icon when one fits, so the
// meaning never rests on colour alone.
export default function Badge({
    tone = 'neutral',
    icon: Icon,
    pulse = false,
    className = '',
    children,
}: {
    tone?: Tone;
    icon?: LucideIcon;
    pulse?: boolean;
    className?: string;
    children: ReactNode;
}) {
    return (
        <span
            className={`inline-flex items-center gap-1 rounded-full px-2 py-0.5 text-xs font-medium whitespace-nowrap ring-1 ring-inset ${tones[tone]} ${className}`}
        >
            {Icon && <Icon aria-hidden className={`size-3.5 ${pulse ? 'motion-safe:animate-pulse' : ''}`} />}
            {children}
        </span>
    );
}
