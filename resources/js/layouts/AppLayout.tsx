import { AbilityProvider } from '@casl/react';
import { Link, usePage } from '@inertiajs/react';
import {
    Bot,
    CircleUserRound,
    FlaskConical,
    LayoutDashboard,
    LogOut,
    Megaphone,
    Menu,
    Palette,
    Plus,
    ScrollText,
    Store,
    TriangleAlert,
    Users,
    X,
    type LucideIcon,
} from 'lucide-react';
import { useEffect, useState, type ReactNode } from 'react';

import { useAppAbility, type Action, type AppAbility, type SharedProps, type Subject } from '../abilities';
import FlashToast from '../components/ui/FlashToast';
import { buttonClass } from '../components/ui/Button';
import { ErrorBoundary } from '../errors';

interface NavItem {
    href: string;
    label: string;
    icon: LucideIcon;
    // The ability a user needs to see the item.
    can: [Action, Subject];
}

const navigation: { label: string; items: NavItem[] }[] = [
    {
        label: 'Çalışma',
        items: [
            { href: '/dashboard', label: 'Dashboard', icon: LayoutDashboard, can: ['view', 'Dashboard'] },
            { href: '/campaigns', label: 'Kampanyalar', icon: Megaphone, can: ['view', 'Campaign'] },
            { href: '/segments/lab', label: 'Segment Lab', icon: FlaskConical, can: ['use', 'SegmentLab'] },
        ],
    },
    {
        label: 'Yapılandırma',
        items: [
            { href: '/themes', label: 'Temalar', icon: Palette, can: ['manage', 'Theme'] },
            { href: '/settings/brand', label: 'Marka', icon: Store, can: ['manage', 'BrandSettings'] },
            { href: '/settings/ai', label: 'AI ayarları', icon: Bot, can: ['manage', 'AISettings'] },
            { href: '/audit', label: 'Denetim', icon: ScrollText, can: ['view', 'AuditLog'] },
            { href: '/users', label: 'Kullanıcılar', icon: Users, can: ['manage', 'User'] },
        ],
    },
];

function visibleNavigation(ability: AppAbility) {
    return navigation
        .map((group) => ({ ...group, items: group.items.filter((item) => ability.can(...item.can)) }))
        .filter((group) => group.items.length > 0);
}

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
    const { url, flash, props } = usePage<SharedProps>();
    const [menuOpen, setMenuOpen] = useState(false);
    const user = props.auth?.user;
    const ability = useAppAbility();
    const canCreate = ability.can('create', 'Campaign');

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
        <AbilityProvider value={ability}>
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
                    {canCreate ? (
                        <Link
                            href="/campaigns/create"
                            aria-label="Yeni kampanya"
                            className={buttonClass('primary', 'sm')}
                        >
                            <Plus aria-hidden className="size-4" />
                        </Link>
                    ) : (
                        <span className="size-8" />
                    )}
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

                    {canCreate && (
                        <div className="p-4">
                            <Link href="/campaigns/create" className={buttonClass('primary', 'md', 'w-full')}>
                                <Plus aria-hidden className="size-4" />
                                Yeni kampanya
                            </Link>
                        </div>
                    )}

                    <nav aria-label="Ana menü" className="flex flex-1 flex-col gap-6 overflow-y-auto px-3 pt-4 pb-6">
                        {visibleNavigation(ability).map((group) => (
                            <div key={group.label} className="flex flex-col gap-1">
                                <p className="px-3 pb-1 text-xs font-medium tracking-wide text-ink-subtle">
                                    {group.label}
                                </p>
                                {group.items.map((item) => (
                                    <NavLink key={item.href} item={item} active={isActive(url, item.href)} />
                                ))}
                            </div>
                        ))}
                    </nav>

                    {user && <UserMenu name={user.name} email={user.email} active={isActive(url, '/account')} />}
                </aside>

                <div className="lg:pl-60">
                    <main
                        id="main"
                        tabIndex={-1}
                        className="mx-auto flex max-w-7xl flex-col gap-6 px-4 py-6 sm:px-6 lg:px-8 lg:py-8"
                    >
                        {props.llmMocked && <MockBanner />}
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
        </AbilityProvider>
    );
}

// MockBanner says that Claude's answers come from the built-in mock (llm/mock.go),
// written from the request with fixed rules, because no API key is set.
function MockBanner() {
    return (
        <div
            role="note"
            className="flex items-start gap-3 rounded-md border border-warning/30 bg-warning-soft px-4 py-3 text-sm text-warning-ink"
        >
            <TriangleAlert aria-hidden className="mt-0.5 size-4 shrink-0" />
            <p>
                <strong className="font-semibold">Mock Claude modu.</strong> ANTHROPIC_API_KEY tanımlı olmadığı için
                plan, segment, içerik ve özetler kurallı bir mock tarafından üretiliyor. Gerçek Claude için anahtarı
                .env dosyasına ekleyip servisleri yeniden başlatın.
            </p>
        </div>
    );
}

function UserMenu({ name, email, active }: { name: string; email: string; active: boolean }) {
    return (
        <div className="flex flex-col gap-1 border-t border-line p-3">
            <Link
                href="/account"
                aria-current={active ? 'page' : undefined}
                className={`flex items-center gap-3 rounded-md px-3 py-2 text-sm transition-colors duration-150 ${
                    active ? 'bg-primary-soft text-primary-ink' : 'text-ink-muted hover:bg-subtle hover:text-ink'
                }`}
            >
                <CircleUserRound aria-hidden className="size-5 shrink-0 text-ink-subtle" />
                <span className="flex min-w-0 flex-col">
                    <span className="truncate font-medium text-ink">{name}</span>
                    <span className="truncate text-xs">{email}</span>
                </span>
            </Link>
            <Link
                href="/logout"
                method="post"
                as="button"
                className="flex h-9 items-center gap-3 rounded-md px-3 text-sm font-medium text-ink-muted transition-colors duration-150 hover:bg-subtle hover:text-ink"
            >
                <LogOut aria-hidden className="size-4 text-ink-subtle" />
                Çıkış yap
            </Link>
        </div>
    );
}

function isActive(url: string, href: string) {
    return url === href || url.startsWith(`${href}/`) || url.startsWith(`${href}?`);
}

function Brand() {
    return (
        <Link href="/" className="flex items-center gap-2 rounded-md text-sm font-semibold tracking-tight">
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
