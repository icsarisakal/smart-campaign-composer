import { useForm } from '@inertiajs/react';
import { useState } from 'react';

import AppLayout from '../../layouts/AppLayout';

type Channel = 'sms' | 'email';

interface Field {
    field: string;
    label: string;
    type: 'number' | 'enum' | 'boolean';
    operators: string[];
    enum_values?: string[];
    description?: string;
}

interface Catalog {
    fields: Field[];
    events: { event_type: string; label: string; filters: Field[] }[];
}

interface SampleCustomer {
    customer_id: number;
    name: string;
    city: string | null;
    age: number | null;
    total_orders: number;
    total_spent: string;
    days_since_last_order: number | null;
    channels: Channel[] | null;
}

interface Preview {
    total_matched: number;
    reachable: number;
    reachable_sms: number | null;
    reachable_email: number | null;
    excluded_no_consent: number;
    excluded_freq_cap: number;
    sample: SampleCustomer[] | null;
    warnings: string[] | null;
}

interface Props {
    catalog: Catalog;
    example: string;
    model: string;
}

const channelLabels: Record<Channel, string> = { sms: 'SMS', email: 'E-posta' };

export default function Lab({ catalog, example, model }: Props) {
    const [preview, setPreview] = useState<Preview | null>(null);

    const draft = useForm<{ description: string; channels: Channel[] }>({ description: '', channels: ['sms'] });
    const definition = useForm({ definition: example });

    function takeDefinition(flash: Record<string, unknown>) {
        if (typeof flash.definition === 'string') {
            definition.setData('definition', flash.definition);
        }
    }

    function generate(event: React.FormEvent) {
        event.preventDefault();
        draft.post('/segments/lab/drafts', {
            preserveState: true,
            preserveScroll: true,
            onFlash: (flash) => {
                takeDefinition(flash);
                setPreview(null);
            },
        });
    }

    function runPreview(event: React.FormEvent) {
        event.preventDefault();
        definition.post('/segments/lab/previews', {
            preserveState: true,
            preserveScroll: true,
            onFlash: (flash) => {
                takeDefinition(flash);
                setPreview((flash.preview as Preview | undefined) ?? null);
            },
        });
    }

    function toggleChannel(channel: Channel) {
        const channels = draft.data.channels.includes(channel)
            ? draft.data.channels.filter((c) => c !== channel)
            : [...draft.data.channels, channel];
        draft.setData('channels', channels);
    }

    return (
        <AppLayout title="Segment Lab">
            <p className="-mt-3 text-sm text-stone-500">
                Kitleyi doğal dille tarif edin; Claude ({model}) bir segment tanımı yazsın. Tanımı JSON olarak
                düzenleyip kimlere ulaşacağını önizleyin. AI SQL yazmaz: tanım izinli alan kataloğuna göre doğrulanır ve
                parametreli sorguya çevrilir.
            </p>

            <div className="grid gap-6 lg:grid-cols-2">
                <form
                    onSubmit={generate}
                    className="flex flex-col gap-4 rounded-lg border border-stone-200 bg-white p-6"
                >
                    <h2 className="font-medium">Kitle tarifi</h2>
                    <textarea
                        value={draft.data.description}
                        onChange={(e) => draft.setData('description', e.target.value)}
                        rows={6}
                        placeholder="Örn. İstanbul'da yaşayan, son 60 günde en az 3 kez kozmetik ürünü görüntülemiş ama son 30 günde sipariş vermemiş kadınlar"
                        className="w-full rounded-md border border-stone-300 px-3 py-2 text-sm"
                    />
                    {draft.errors.description && (
                        <p className="text-sm whitespace-pre-line text-red-600">{draft.errors.description}</p>
                    )}
                    <div className="flex items-center gap-4 text-sm">
                        <span className="text-stone-500">Kanallar</span>
                        {(['sms', 'email'] as Channel[]).map((channel) => (
                            <label key={channel} className="flex items-center gap-2">
                                <input
                                    type="checkbox"
                                    checked={draft.data.channels.includes(channel)}
                                    onChange={() => toggleChannel(channel)}
                                    className="accent-stone-900"
                                />
                                {channelLabels[channel]}
                            </label>
                        ))}
                    </div>
                    {draft.errors.channels && <p className="text-sm text-red-600">{draft.errors.channels}</p>}
                    <div>
                        <button
                            type="submit"
                            disabled={draft.processing}
                            className="rounded-md bg-stone-900 px-4 py-2 text-sm font-medium text-white transition hover:bg-stone-700 disabled:opacity-50"
                        >
                            {draft.processing ? 'Claude yazıyor…' : 'AI ile oluştur'}
                        </button>
                    </div>
                </form>

                <form
                    onSubmit={runPreview}
                    className="flex flex-col gap-4 rounded-lg border border-stone-200 bg-white p-6"
                >
                    <h2 className="font-medium">Segment tanımı (JSON)</h2>
                    <textarea
                        value={definition.data.definition}
                        onChange={(e) => definition.setData('definition', e.target.value)}
                        rows={16}
                        spellCheck={false}
                        className="w-full rounded-md border border-stone-300 px-3 py-2 font-mono text-xs"
                    />
                    {definition.errors.definition && (
                        <p className="text-sm whitespace-pre-line text-red-600">{definition.errors.definition}</p>
                    )}
                    <div>
                        <button
                            type="submit"
                            disabled={definition.processing}
                            className="rounded-md bg-stone-900 px-4 py-2 text-sm font-medium text-white transition hover:bg-stone-700 disabled:opacity-50"
                        >
                            {definition.processing ? 'Hesaplanıyor…' : 'Önizle'}
                        </button>
                    </div>
                </form>
            </div>

            {preview && <PreviewResult preview={preview} />}

            <CatalogReference catalog={catalog} />
        </AppLayout>
    );
}

function PreviewResult({ preview }: { preview: Preview }) {
    const stats = [
        { label: 'Eşleşen', value: preview.total_matched },
        { label: 'Ulaşılabilir', value: preview.reachable },
        { label: 'SMS', value: preview.reachable_sms },
        { label: 'E-posta', value: preview.reachable_email },
        { label: 'İzinsiz / adressiz', value: preview.excluded_no_consent },
        { label: 'Frekans sınırı', value: preview.excluded_freq_cap },
    ];

    return (
        <section className="flex flex-col gap-4 rounded-lg border border-stone-200 bg-white p-6">
            <h2 className="font-medium">Önizleme</h2>
            <dl className="grid grid-cols-2 gap-3 sm:grid-cols-3 lg:grid-cols-6">
                {stats.map((stat) => (
                    <div key={stat.label} className="rounded-md bg-stone-50 px-3 py-2">
                        <dt className="text-xs text-stone-500">{stat.label}</dt>
                        <dd className="text-lg font-semibold tabular-nums">
                            {stat.value === null ? '–' : stat.value.toLocaleString('tr-TR')}
                        </dd>
                    </div>
                ))}
            </dl>

            {preview.warnings?.map((warning) => (
                <p
                    key={warning}
                    className="rounded-md border border-amber-200 bg-amber-50 px-3 py-2 text-sm text-amber-800"
                >
                    {warning}
                </p>
            ))}

            {preview.sample && preview.sample.length > 0 && (
                <div className="overflow-x-auto">
                    <table className="w-full text-left text-sm">
                        <thead className="text-stone-500">
                            <tr>
                                <th className="py-2 font-normal">Müşteri</th>
                                <th className="py-2 font-normal">Şehir</th>
                                <th className="py-2 font-normal">Yaş</th>
                                <th className="py-2 font-normal">Sipariş</th>
                                <th className="py-2 font-normal">Harcama (TRY)</th>
                                <th className="py-2 font-normal">Son sipariş</th>
                                <th className="py-2 font-normal">Kanal</th>
                            </tr>
                        </thead>
                        <tbody className="divide-y divide-stone-100">
                            {preview.sample.map((c) => (
                                <tr key={c.customer_id}>
                                    <td className="py-2">{c.name}</td>
                                    <td className="py-2">{c.city ?? '–'}</td>
                                    <td className="py-2 tabular-nums">{c.age ?? '–'}</td>
                                    <td className="py-2 tabular-nums">{c.total_orders}</td>
                                    <td className="py-2 tabular-nums">{c.total_spent}</td>
                                    <td className="py-2">
                                        {c.days_since_last_order === null ? '–' : `${c.days_since_last_order} gün önce`}
                                    </td>
                                    <td className="py-2">
                                        {(c.channels ?? []).map((ch) => channelLabels[ch]).join(', ')}
                                    </td>
                                </tr>
                            ))}
                        </tbody>
                    </table>
                </div>
            )}
        </section>
    );
}

function CatalogReference({ catalog }: { catalog: Catalog }) {
    return (
        <details className="rounded-lg border border-stone-200 bg-white p-6">
            <summary className="cursor-pointer font-medium">Alan kataloğu</summary>
            <div className="mt-4 grid gap-6 lg:grid-cols-2">
                <div>
                    <h3 className="text-sm font-medium text-stone-700">Müşteri alanları</h3>
                    <ul className="mt-2 flex flex-col gap-2 text-sm">
                        {catalog.fields.map((f) => (
                            <li key={f.field}>
                                <code className="text-xs">{f.field}</code> · {f.label}
                                <span className="text-stone-500"> · {f.operators.join(', ')}</span>
                                {f.enum_values && (
                                    <span className="block text-xs text-stone-500">{f.enum_values.join(', ')}</span>
                                )}
                            </li>
                        ))}
                    </ul>
                </div>
                <div>
                    <h3 className="text-sm font-medium text-stone-700">Olaylar</h3>
                    <ul className="mt-2 flex flex-col gap-2 text-sm">
                        {catalog.events.map((e) => (
                            <li key={e.event_type}>
                                <code className="text-xs">{e.event_type}</code> · {e.label}
                                <span className="block text-xs text-stone-500">
                                    Filtreler: {e.filters.map((f) => f.field).join(', ')}
                                </span>
                            </li>
                        ))}
                    </ul>
                </div>
            </div>
        </details>
    );
}
