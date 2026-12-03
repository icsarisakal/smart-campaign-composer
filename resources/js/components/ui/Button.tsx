import { LoaderCircle, type LucideIcon } from 'lucide-react';
import type { ButtonHTMLAttributes } from 'react';

export type ButtonVariant = 'primary' | 'secondary' | 'ghost' | 'success' | 'danger' | 'danger-ghost';
export type ButtonSize = 'sm' | 'md';

const variants: Record<ButtonVariant, string> = {
    primary: 'bg-primary text-white shadow-xs hover:bg-primary-hover',
    secondary: 'border border-line-strong bg-surface text-ink shadow-xs hover:bg-subtle',
    ghost: 'text-ink-muted hover:bg-subtle hover:text-ink',
    success: 'bg-success text-white shadow-xs hover:bg-success-hover',
    danger: 'bg-danger text-white shadow-xs hover:bg-danger-hover',
    'danger-ghost': 'text-danger-ink hover:bg-danger-soft',
};

const sizes: Record<ButtonSize, string> = {
    sm: 'h-8 gap-1.5 px-3 text-sm',
    md: 'h-10 gap-2 px-4 text-sm',
};

// buttonClass gives a Link or a summary the same look as a Button.
export function buttonClass(variant: ButtonVariant = 'primary', size: ButtonSize = 'md', extra = '') {
    return `inline-flex shrink-0 items-center justify-center rounded-md font-medium whitespace-nowrap transition-colors duration-150 disabled:opacity-50 ${variants[variant]} ${sizes[size]} ${extra}`;
}

interface Props extends ButtonHTMLAttributes<HTMLButtonElement> {
    variant?: ButtonVariant;
    size?: ButtonSize;
    icon?: LucideIcon;
    loading?: boolean;
}

// Button disables itself while loading so a second click cannot send the request again.
export default function Button({
    variant = 'primary',
    size = 'md',
    icon: Icon,
    loading = false,
    disabled,
    className = '',
    type = 'button',
    children,
    ...rest
}: Props) {
    const iconSize = size === 'sm' ? 'size-3.5' : 'size-4';

    return (
        <button
            type={type}
            disabled={disabled || loading}
            aria-busy={loading || undefined}
            className={buttonClass(variant, size, className)}
            {...rest}
        >
            {loading ? (
                <LoaderCircle aria-hidden className={`${iconSize} motion-safe:animate-spin`} />
            ) : (
                Icon && <Icon aria-hidden className={iconSize} />
            )}
            {children}
        </button>
    );
}
