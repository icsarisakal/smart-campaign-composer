export type Channel = 'sms' | 'email';

export const channelLabels: Record<Channel, string> = { sms: 'SMS', email: 'E-posta' };

export interface SampleCustomer {
    customer_id: number;
    name: string;
    city: string | null;
    age: number | null;
    total_orders: number;
    total_spent: string;
    days_since_last_order: number | null;
    channels: Channel[] | null;
}

export interface Preview {
    total_matched: number;
    reachable: number;
    reachable_sms: number | null;
    reachable_email: number | null;
    excluded_no_consent: number;
    excluded_freq_cap: number;
    sample: SampleCustomer[] | null;
    warnings: string[] | null;
}

export default function SegmentPreview({ preview }: { preview: Preview }) {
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
