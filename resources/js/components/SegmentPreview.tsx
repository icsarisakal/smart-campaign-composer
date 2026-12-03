import { TriangleAlert } from 'lucide-react';

import Card from './ui/Card';
import Table, { td, tdNum, th, thNum } from './ui/Table';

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

// PreviewStats shows who a segment reaches: the counts, the warnings and a sample.
export function PreviewStats({ preview }: { preview: Preview }) {
    const stats = [
        { label: 'Eşleşen', value: preview.total_matched },
        { label: 'Ulaşılabilir', value: preview.reachable, strong: true },
        { label: 'SMS', value: preview.reachable_sms },
        { label: 'E-posta', value: preview.reachable_email },
        { label: 'İzinsiz / adressiz', value: preview.excluded_no_consent },
        { label: 'Frekans sınırı', value: preview.excluded_freq_cap },
    ];

    return (
        <div className="flex flex-col gap-4">
            <dl className="grid grid-cols-2 gap-3 sm:grid-cols-3 lg:grid-cols-6">
                {stats.map((stat) => (
                    <div
                        key={stat.label}
                        className={`rounded-md border px-3 py-2 ${stat.strong ? 'border-primary/20 bg-primary-soft' : 'border-line bg-subtle'}`}
                    >
                        <dt className="text-xs text-ink-muted">{stat.label}</dt>
                        <dd className={`text-lg font-semibold tabular-nums ${stat.strong ? 'text-primary-ink' : ''}`}>
                            {stat.value === null ? '–' : stat.value.toLocaleString('tr-TR')}
                        </dd>
                    </div>
                ))}
            </dl>

            {preview.warnings?.map((warning) => (
                <p
                    key={warning}
                    className="flex items-start gap-2 rounded-md border border-warning/30 bg-warning-soft px-3 py-2 text-sm text-warning-ink"
                >
                    <TriangleAlert aria-hidden className="mt-0.5 size-4 shrink-0" />
                    {warning}
                </p>
            ))}

            {preview.sample && preview.sample.length > 0 && (
                <div className="flex flex-col gap-2">
                    <h3 className="text-sm font-medium text-ink-muted">Örnek müşteriler</h3>
                    <Table
                        head={
                            <>
                                <th className={th}>Müşteri</th>
                                <th className={th}>Şehir</th>
                                <th className={thNum}>Yaş</th>
                                <th className={thNum}>Sipariş</th>
                                <th className={thNum}>Harcama (TRY)</th>
                                <th className={th}>Son sipariş</th>
                                <th className={th}>Kanal</th>
                            </>
                        }
                    >
                        {preview.sample.map((c) => (
                            <tr key={c.customer_id} className="hover:bg-canvas">
                                <td className={td}>{c.name}</td>
                                <td className={td}>{c.city ?? '–'}</td>
                                <td className={tdNum}>{c.age ?? '–'}</td>
                                <td className={tdNum}>{c.total_orders}</td>
                                <td className={tdNum}>{c.total_spent}</td>
                                <td className={td}>
                                    {c.days_since_last_order === null ? '–' : `${c.days_since_last_order} gün önce`}
                                </td>
                                <td className={td}>{(c.channels ?? []).map((ch) => channelLabels[ch]).join(', ')}</td>
                            </tr>
                        ))}
                    </Table>
                </div>
            )}
        </div>
    );
}

export default function SegmentPreview({ preview }: { preview: Preview }) {
    return (
        <Card title="Önizleme">
            <PreviewStats preview={preview} />
        </Card>
    );
}
