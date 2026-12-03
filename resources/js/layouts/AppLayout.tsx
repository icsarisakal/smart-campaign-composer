import { Link, usePage } from '@inertiajs/react';
import type { ReactNode } from 'react';

import { ErrorBoundary } from '../errors';

const navigation = [
    { href: '/dashboard', label: 'Dashboard' },
    { href: '/campaigns', label: 'Kampanyalar' },
    { href: '/segments/lab', label: 'Segment Lab' },
    { href: '/themes', label: 'Temalar' },
    { href: '/settings/brand', label: 'Marka' },
    { href: '/settings/ai', label: 'AI ayarları' },
    { href: '/audit', label: 'Denetim' },
];

export default function AppLayout({ title, children }: { title: string; children: ReactNode }) {
    const { url, flash } = usePage();
    const { toast, error } = flash;

    return (
        <div className="min-h-screen bg-stone-50 text-stone-900">
            <header className="border-b border-stone-200 bg-white">
                <div className="mx-auto flex max-w-5xl items-center justify-between gap-6 px-6 py-4">
                    <Link href="/dashboard" className="text-sm font-semibold tracking-tight">
                        Smart Campaign Composer
                    </Link>
                    <nav className="flex gap-1 text-sm">
                        {navigation.map((item) => (
                            <Link
                                key={item.href}
                                href={item.href}
                                className={`rounded-md px-3 py-1.5 transition ${
                                    url.startsWith(item.href)
                                        ? 'bg-stone-900 text-white'
                                        : 'text-stone-600 hover:bg-stone-100'
                                }`}
                            >
                                {item.label}
                            </Link>
                        ))}
                    </nav>
                </div>
            </header>

            <main className="mx-auto flex max-w-5xl flex-col gap-6 px-6 py-10">
                <h1 className="text-2xl font-semibold tracking-tight">{title}</h1>
                {typeof toast === 'string' && (
                    <div
                        role="status"
                        className="rounded-md border border-emerald-200 bg-emerald-50 px-4 py-3 text-sm text-emerald-800"
                    >
                        {toast}
                    </div>
                )}
                {typeof error === 'string' && (
                    <div
                        role="alert"
                        className="rounded-md border border-red-200 bg-red-50 px-4 py-3 text-sm text-red-800"
                    >
                        {error}
                    </div>
                )}
                {/* A new page starts with a fresh boundary. */}
                <ErrorBoundary key={url}>{children}</ErrorBoundary>
            </main>
        </div>
    );
}
