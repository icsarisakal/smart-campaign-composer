import { cardClass } from './Card';

export function Skeleton({ className = '' }: { className?: string }) {
    return <div aria-hidden className={`rounded-md bg-subtle motion-safe:animate-pulse ${className}`} />;
}

// SkeletonCard holds a part's place while Claude writes it.
export function SkeletonCard({ label }: { label: string }) {
    return (
        <div className={`${cardClass} flex flex-col gap-4 p-5 sm:p-6`} role="status">
            <span className="sr-only">{label} hazırlanıyor</span>
            <div className="flex items-center justify-between gap-3">
                <Skeleton className="h-5 w-28" />
                <Skeleton className="h-5 w-20 rounded-full" />
            </div>
            <Skeleton className="h-4 w-full" />
            <Skeleton className="h-4 w-11/12" />
            <Skeleton className="h-4 w-3/4" />
            <Skeleton className="h-24 w-full" />
        </div>
    );
}
