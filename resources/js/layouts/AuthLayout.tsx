import { usePage } from '@inertiajs/react';
import { Megaphone } from 'lucide-react';
import type { ReactNode } from 'react';

import FlashToast from '../components/ui/FlashToast';

// AuthLayout frames the pages a signed-out visitor sees: sign-in, the two-factor
// code and the first-run setup.
export default function AuthLayout({
    title,
    description,
    children,
}: {
    title: string;
    description?: ReactNode;
    children: ReactNode;
}) {
    const { flash } = usePage();

    return (
        <div className="flex min-h-dvh items-center justify-center bg-canvas px-4 py-10 text-ink">
            <main className="flex w-full max-w-md flex-col gap-6">
                <div className="flex items-center gap-2 text-sm font-semibold tracking-tight">
                    <span
                        aria-hidden
                        className="flex size-8 items-center justify-center rounded-md bg-primary text-white"
                    >
                        <Megaphone className="size-4" />
                    </span>
                    Smart Campaign Composer
                </div>
                <section className="flex flex-col gap-5 rounded-lg border border-line bg-surface p-6 shadow-xs sm:p-8">
                    <div className="flex flex-col gap-1.5">
                        <h1 className="text-xl font-semibold tracking-tight">{title}</h1>
                        {description && <div className="text-sm text-ink-muted">{description}</div>}
                    </div>
                    {children}
                </section>
            </main>
            <FlashToast flash={flash as Record<string, unknown>} />
        </div>
    );
}
