import { Link, router } from '@inertiajs/react';
import { ChevronLeft, ChevronRight, Filter, ScrollText, X } from 'lucide-react';

import { ActorBadge, actorLabels, type Actor } from '../../components/campaign/Timeline';
import { formatDateTime } from '../../components/charts/format';
import Badge from '../../components/ui/Badge';
import { buttonClass } from '../../components/ui/Button';
import Card from '../../components/ui/Card';
import Disclosure from '../../components/ui/Disclosure';
import EmptyState from '../../components/ui/EmptyState';
import { inputClass } from '../../components/ui/Field';
import Table, { td, th } from '../../components/ui/Table';
import AppLayout from '../../layouts/AppLayout';

interface Entry {
    id: number;
    entity_type: string;
    entity_id: number;
    action: string;
    actor: Actor;
    user_id: number | null;
    diff: Record<string, unknown>;
    created_at: string;
}

interface Filters {
    entity: string;
    actor: string;
    entity_id: number;
}

const entityLabels: Record<string, string> = {
    campaign: 'Kampanya',
    settings: 'Ayarlar',
    brand_theme: 'Tema',
    customer: 'Müşteri',
    suppression: 'Kara liste',
    user: 'Kullanıcı',
};

function entityLink(e: Entry) {
    if (e.entity_type === 'campaign') {
        return `/campaigns/${e.entity_id}`;
    }
    if (e.entity_type === 'brand_theme') {
        return `/themes/${e.entity_id}`;
    }
    if (e.entity_type === 'user') {
        return `/users/${e.entity_id}/edit`;
    }
    return null;
}

// Audit lists who changed what, newest first. Entries are append-only.
export default function Index({
    entries,
    page,
    more,
    filters,
    entity_types,
    users,
}: {
    users: Record<string, string>;
    entries: Entry[];
    page: number;
    more: boolean;
    filters: Filters;
    entity_types: string[];
}) {
    function filter(next: Partial<Filters>) {
        const merged = { ...filters, ...next };
        const query: Record<string, string> = {};
        if (merged.entity) {
            query.entity = merged.entity;
        }
        if (merged.actor) {
            query.actor = merged.actor;
        }
        if (merged.entity && merged.entity_id > 0 && next.entity === undefined) {
            query.entity_id = String(merged.entity_id);
        }
        router.get('/audit', query, { preserveScroll: true });
    }

    const pageQuery = (n: number) => {
        const params = new URLSearchParams();
        if (filters.entity) params.set('entity', filters.entity);
        if (filters.actor) params.set('actor', filters.actor);
        if (filters.entity_id > 0) params.set('entity_id', String(filters.entity_id));
        params.set('page', String(n));
        return `/audit?${params.toString()}`;
    };

    const filtered = filters.entity !== '' || filters.actor !== '' || filters.entity_id > 0;

    return (
        <AppLayout
            title="Denetim kayıtları"
            description="Kim neyi ne zaman değiştirdi, en yeniden eskiye. Kayıtlar silinemez ve değiştirilemez."
        >
            <div className="flex flex-wrap items-center gap-3 text-sm">
                <Filter aria-hidden className="size-4 text-ink-subtle" />
                <select
                    aria-label="Kayıt türü"
                    value={filters.entity}
                    onChange={(e) => filter({ entity: e.target.value })}
                    className={`${inputClass} w-auto`}
                >
                    <option value="">Bütün kayıtlar</option>
                    {entity_types.map((t) => (
                        <option key={t} value={t}>
                            {entityLabels[t] ?? t}
                        </option>
                    ))}
                </select>
                <select
                    aria-label="Kim"
                    value={filters.actor}
                    onChange={(e) => filter({ actor: e.target.value })}
                    className={`${inputClass} w-auto`}
                >
                    <option value="">Herkes</option>
                    {(Object.keys(actorLabels) as Actor[]).map((a) => (
                        <option key={a} value={a}>
                            {actorLabels[a]}
                        </option>
                    ))}
                </select>
                {filters.entity_id > 0 && (
                    <Badge tone="primary">
                        {entityLabels[filters.entity] ?? filters.entity} #{filters.entity_id}
                    </Badge>
                )}
                {filtered && (
                    <Link href="/audit" className={buttonClass('ghost', 'sm')}>
                        <X aria-hidden className="size-3.5" />
                        Filtreyi temizle
                    </Link>
                )}
            </div>

            {entries.length === 0 ? (
                <EmptyState icon={ScrollText} title="Kayıt yok">
                    {filtered ? 'Bu filtreye uyan kayıt bulunamadı.' : 'Henüz denetim kaydı oluşmadı.'}
                </EmptyState>
            ) : (
                <Card>
                    <Table
                        head={
                            <>
                                <th className={th}>Zaman</th>
                                <th className={th}>Kayıt</th>
                                <th className={th}>İşlem</th>
                                <th className={th}>Kim</th>
                                <th className={th}>Değişiklik</th>
                            </>
                        }
                    >
                        {entries.map((e) => {
                            const link = entityLink(e);
                            const label = `${entityLabels[e.entity_type] ?? e.entity_type} #${e.entity_id}`;
                            return (
                                <tr key={e.id} className="align-top">
                                    <td className={`${td} text-xs whitespace-nowrap text-ink-subtle tabular-nums`}>
                                        {formatDateTime(e.created_at, 'seconds')}
                                    </td>
                                    <td className={`${td} whitespace-nowrap`}>
                                        {link ? (
                                            <Link
                                                href={link}
                                                className="font-medium underline-offset-2 hover:text-primary-ink hover:underline"
                                            >
                                                {label}
                                            </Link>
                                        ) : (
                                            label
                                        )}
                                    </td>
                                    <td className={`${td} font-mono text-xs`}>{e.action}</td>
                                    <td className={td}>
                                        <div className="flex flex-col items-start gap-1">
                                            <ActorBadge actor={e.actor} />
                                            {e.user_id !== null && (
                                                <span className="text-xs text-ink-muted">
                                                    {users[String(e.user_id)] ?? `#${e.user_id}`}
                                                </span>
                                            )}
                                        </div>
                                    </td>
                                    <td className={td}>
                                        {Object.keys(e.diff).length > 0 && (
                                            <Disclosure summary={Object.keys(e.diff).join(', ')}>
                                                <pre className="max-w-xl overflow-x-auto rounded-md border border-line bg-subtle p-2 font-mono text-xs whitespace-pre-wrap">
                                                    {JSON.stringify(e.diff, null, 2)}
                                                </pre>
                                            </Disclosure>
                                        )}
                                    </td>
                                </tr>
                            );
                        })}
                    </Table>
                </Card>
            )}

            {(page > 1 || more) && (
                <nav aria-label="Sayfalar" className="flex gap-2">
                    {page > 1 && (
                        <Link href={pageQuery(page - 1)} className={buttonClass('secondary', 'sm')}>
                            <ChevronLeft aria-hidden className="size-4" />
                            Daha yeni
                        </Link>
                    )}
                    {more && (
                        <Link href={pageQuery(page + 1)} className={buttonClass('secondary', 'sm')}>
                            Daha eski
                            <ChevronRight aria-hidden className="size-4" />
                        </Link>
                    )}
                </nav>
            )}
        </AppLayout>
    );
}
