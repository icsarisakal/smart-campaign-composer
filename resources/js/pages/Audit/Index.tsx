import { Link, router } from '@inertiajs/react';

import { ActorBadge, actorLabels, type Actor } from '../../components/campaign/Timeline';
import AppLayout from '../../layouts/AppLayout';

interface Entry {
    id: number;
    entity_type: string;
    entity_id: number;
    action: string;
    actor: Actor;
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
};

function entityLink(e: Entry) {
    if (e.entity_type === 'campaign') {
        return `/campaigns/${e.entity_id}`;
    }
    if (e.entity_type === 'brand_theme') {
        return `/themes/${e.entity_id}`;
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
}: {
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

    return (
        <AppLayout title="Denetim kayıtları">
            <div className="-mt-3 flex flex-wrap items-center gap-3 text-sm">
                <select
                    value={filters.entity}
                    onChange={(e) => filter({ entity: e.target.value })}
                    className="rounded-md border border-stone-300 bg-white px-2 py-1"
                >
                    <option value="">Bütün kayıtlar</option>
                    {entity_types.map((t) => (
                        <option key={t} value={t}>
                            {entityLabels[t] ?? t}
                        </option>
                    ))}
                </select>
                <select
                    value={filters.actor}
                    onChange={(e) => filter({ actor: e.target.value })}
                    className="rounded-md border border-stone-300 bg-white px-2 py-1"
                >
                    <option value="">Herkes</option>
                    {(Object.keys(actorLabels) as Actor[]).map((a) => (
                        <option key={a} value={a}>
                            {actorLabels[a]}
                        </option>
                    ))}
                </select>
                {filters.entity_id > 0 && (
                    <span className="text-stone-600">
                        {entityLabels[filters.entity] ?? filters.entity} #{filters.entity_id}
                    </span>
                )}
            </div>

            {entries.length === 0 ? (
                <p className="text-sm text-stone-600">Kayıt yok.</p>
            ) : (
                <table className="w-full text-left text-sm">
                    <thead className="text-stone-500">
                        <tr>
                            <th className="py-1 font-normal">Zaman</th>
                            <th className="py-1 font-normal">Kayıt</th>
                            <th className="py-1 font-normal">İşlem</th>
                            <th className="py-1 font-normal">Kim</th>
                            <th className="py-1 font-normal">Değişiklik</th>
                        </tr>
                    </thead>
                    <tbody className="divide-y divide-stone-100 align-top">
                        {entries.map((e) => {
                            const link = entityLink(e);
                            const label = `${entityLabels[e.entity_type] ?? e.entity_type} #${e.entity_id}`;
                            return (
                                <tr key={e.id}>
                                    <td className="py-1.5 text-xs text-stone-500 tabular-nums">
                                        {new Date(e.created_at).toLocaleString('tr-TR', {
                                            timeZone: 'Europe/Istanbul',
                                            dateStyle: 'short',
                                            timeStyle: 'medium',
                                        })}
                                    </td>
                                    <td className="py-1.5">
                                        {link ? (
                                            <Link href={link} className="underline-offset-2 hover:underline">
                                                {label}
                                            </Link>
                                        ) : (
                                            label
                                        )}
                                    </td>
                                    <td className="py-1.5 font-mono text-xs">{e.action}</td>
                                    <td className="py-1.5">
                                        <ActorBadge actor={e.actor} />
                                    </td>
                                    <td className="py-1.5">
                                        {Object.keys(e.diff).length > 0 && (
                                            <details>
                                                <summary className="cursor-pointer text-stone-500">
                                                    {Object.keys(e.diff).join(', ')}
                                                </summary>
                                                <pre className="mt-1 max-w-xl overflow-x-auto rounded bg-stone-50 p-2 text-xs whitespace-pre-wrap">
                                                    {JSON.stringify(e.diff, null, 2)}
                                                </pre>
                                            </details>
                                        )}
                                    </td>
                                </tr>
                            );
                        })}
                    </tbody>
                </table>
            )}

            <div className="flex gap-3 text-sm">
                {page > 1 && (
                    <Link href={pageQuery(page - 1)} className="underline-offset-2 hover:underline">
                        ← Daha yeni
                    </Link>
                )}
                {more && (
                    <Link href={pageQuery(page + 1)} className="underline-offset-2 hover:underline">
                        Daha eski →
                    </Link>
                )}
            </div>
        </AppLayout>
    );
}
