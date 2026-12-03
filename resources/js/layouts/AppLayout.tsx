import { Link, usePage } from '@inertiajs/react';
import {
    Bot,
    FlaskConical,
    LayoutDashboard,
    Megaphone,
    Menu,
    Palette,
    Plus,
    ScrollText,
    Store,
    X,
    type LucideIcon,
} from 'lucide-react';
import { useEffect, useState, type ReactNode } from 'react';

import FlashToast from '../components/ui/FlashToast';
import { buttonClass } from '../components/ui/Button';
import { ErrorBoundary } from '../errors';

interface NavItem {
    href: string;
    label: string;
    icon: LucideIcon;
}

const navigation: { label: string; items: NavItem[] }[] = [
    {
        label: 'Çalışma',
        items: [
            { href: '/dashboard', label: 'Dashboard', icon: LayoutDashboard },
            { href: '/campaigns', label: 'Kampanyalar', icon: Megaphone },
            { href: '/segments/lab', label: 'Segment Lab', icon: FlaskConical },
        ],
    },
    {
        label: 'Yapılandırma',
        items: [
            { href: '/themes', label: 'Temalar', icon: Palette },
            { href: '/settings/brand', label: 'Marka', icon: Store },
            { href: '/settings/ai', label: 'AI ayarları', icon: Bot },
            { href: '/audit', label: 'Denetim', icon: ScrollText },
        ],
    },
];

export default function AppLayout({
    title,
    titleExtra,
    description,
    actions,
    children,
}: {
    title: string;
    titleExtra?: ReactNode;
    description?: ReactNode;
    actions?: ReactNode;
    children: ReactNode;
}) {
    const { url, flash } = usePage();
    const [menuOpen, setMenuOpen] = useState(false);

    useEffect(() => setMenuOpen(false), [url]);

    useEffect(() => {
        if (!menuOpen) {
            return;
        }
        const close = (event: KeyboardEvent) => event.key === 'Escape' && setMenuOpen(false);
        window.addEventListener('keydown', close);
        return () => window.removeEventListener('keydown', close);
    }, [menuOpen]);

    return (
        <div className="min-h-dvh bg-canvas text-ink">
            <a
                href="#main"
                className="sr-only z-50 rounded-md bg-primary px-4 py-2 text-sm font-medium text-white focus:not-sr-only focus:fixed focus:top-3 focus:left-3"
            >
                İçeriğe geç
            </a>

            <header className="sticky top-0 z-30 flex h-14 items-center justify-between gap-3 border-b border-line bg-surface px-4 lg:hidden">
                <button
                    type="button"
                    onClick={() => setMenuOpen(true)}
                    aria-expanded={menuOpen}
                    aria-controls="sidebar"
                    aria-label="Menüyü aç"
                    className="-ml-1 flex size-10 items-center justify-center rounded-md text-ink-muted hover:bg-subtle hover:text-ink"
                >
                    <Menu aria-hidden className="size-5" />
                </button>
                <Brand />
                <Link href="/campaigns/create" aria-label="Yeni kampanya" className={buttonClass('primary', 'sm')}>
                    <Plus aria-hidden className="size-4" />
                </Link>
            </header>

            {menuOpen && (
                <div
                    aria-hidden
                    onClick={() => setMenuOpen(false)}
                    className="fixed inset-0 z-40 bg-ink/40 lg:hidden"
                />
            )}

            <aside
                id="sidebar"
                className={`fixed inset-y-0 left-0 z-40 flex w-64 flex-col border-r border-line bg-surface transition-transform duration-200 lg:w-60 lg:translate-x-0 ${
                    menuOpen ? 'translate-x-0 shadow-lg' : '-translate-x-full max-lg:invisible'
                }`}
            >
                <div className="flex h-14 items-center justify-between gap-2 border-b border-line px-4 lg:h-16">
                    <Brand />
                    <button
                        type="button"
                        onClick={() => setMenuOpen(false)}
                        aria-label="Menüyü kapat"
                        className="flex size-9 items-center justify-center rounded-md text-ink-muted hover:bg-subtle lg:hidden"
                    >
                        <X aria-hidden className="size-5" />
                    </button>
                </div>

                <div className="p-4">
                    <Link href="/campaigns/create" className={buttonClass('primary', 'md', 'w-full')}>
                        <Plus aria-hidden className="size-4" />
                        Yeni kampanya
                    </Link>
                </div>

                <nav aria-label="Ana menü" className="flex flex-1 flex-col gap-6 overflow-y-auto px-3 pb-6">
                    {navigation.map((group) => (
                        <div key={group.label} className="flex flex-col gap-1">
                            <p className="px-3 pb-1 text-xs font-medium tracking-wide text-ink-subtle">{group.label}</p>
                            {group.items.map((item) => (
                                <NavLink key={item.href} item={item} active={isActive(url, item.href)} />
                            ))}
                        </div>
                    ))}
                </nav>
            </aside>

            <div className="lg:pl-60">
                <main
                    id="main"
                    tabIndex={-1}
                    className="mx-auto flex max-w-7xl flex-col gap-6 px-4 py-6 sm:px-6 lg:px-8 lg:py-8"
                >
                    <div className="flex flex-wrap items-start justify-between gap-4">
                        <div className="flex min-w-0 flex-col gap-1.5">
                            <div className="flex flex-wrap items-center gap-3">
                                <h1 className="text-2xl font-semibold tracking-tight text-balance">{title}</h1>
                                {titleExtra}
                            </div>
                            {description && <div className="max-w-3xl text-sm text-ink-muted">{description}</div>}
                        </div>
                        {actions && <div className="flex flex-wrap items-center gap-2">{actions}</div>}
                    </div>
                    {/* A new page starts with a fresh boundary. */}
                    <ErrorBoundary key={url}>{children}</ErrorBoundary>
                </main>
            </div>

            <FlashToast flash={flash as Record<string, unknown>} />
        </div>
    );
}

function isActive(url: string, href: string) {
    return url === href || url.startsWith(`${href}/`) || url.startsWith(`${href}?`);
}

function Brand() {
    return (
        <Link href="/dashboard" className="flex items-center gap-2 rounded-md text-sm font-semibold tracking-tight">
            <span aria-hidden className="flex size-7 items-center justify-center rounded-md bg-primary text-white">
                <Megaphone className="size-4" />
            </span>
            <span>Smart Campaign Composer</span>
        </Link>
    );
}

function NavLink({ item, active }: { item: NavItem; active: boolean }) {
    const Icon = item.icon;

    return (
        <Link
            href={item.href}
            aria-current={active ? 'page' : undefined}
            className={`flex h-9 items-center gap-3 rounded-md px-3 text-sm font-medium transition-colors duration-150 ${
                active ? 'bg-primary-soft text-primary-ink' : 'text-ink-muted hover:bg-subtle hover:text-ink'
            }`}
        >
            <Icon aria-hidden className={`size-4 ${active ? 'text-primary' : 'text-ink-subtle'}`} />
            {item.label}
        </Link>
    );
}
