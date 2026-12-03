import type { Campaign, ChannelDelivery } from './types';

const channelLabels: Record<ChannelDelivery['channel'], string> = { sms: 'SMS', email: 'E-posta' };

const columns: { key: keyof Omit<ChannelDelivery, 'channel'>; label: string; emailOnly?: boolean }[] = [
    { key: 'total', label: 'Toplam' },
    { key: 'queued', label: 'Kuyrukta' },
    { key: 'sent', label: 'Gönderildi' },
    { key: 'delivered', label: 'İletildi' },
    { key: 'failed', label: 'Başarısız' },
    { key: 'skipped', label: 'Atlandı' },
    { key: 'opened', label: 'Açıldı', emailOnly: true },
    { key: 'clicked', label: 'Tıklandı' },
    { key: 'converted', label: 'Dönüşüm' },
    { key: 'unsubscribed', label: 'Ret' },
];

// DeliveryPanel counts a campaign's messages once sending has started. While it is
// sending the page polls; afterwards the counts are as fresh as the page.
export default function DeliveryPanel({ campaign, delivery }: { campaign: Campaign; delivery: ChannelDelivery[] }) {
    const total = delivery.reduce((sum, d) => sum + d.total, 0);
    const done = delivery.reduce((sum, d) => sum + d.total - d.queued, 0);
    const percent = total === 0 ? 100 : Math.round((done / total) * 100);

    return (
        <section className="flex flex-col gap-4 rounded-lg border border-stone-200 bg-white p-6">
            <div className="flex flex-wrap items-baseline justify-between gap-2">
                <h2 className="font-medium">Gönderim</h2>
                <span className="text-sm text-stone-500">
                    {campaign.stage === 'sending' ? `${done} / ${total} işlendi` : `${total} mesaj`}
                </span>
            </div>

            {campaign.stage === 'sending' && (
                <div className="h-2 overflow-hidden rounded-full bg-stone-100">
                    <div className="h-full bg-emerald-600 transition-all" style={{ width: `${percent}%` }} />
                </div>
            )}

            {total === 0 ? (
                <p className="text-sm text-stone-600">Gönderim anında ulaşılabilir alıcı kalmadı.</p>
            ) : (
                <table className="w-full text-left text-sm">
                    <thead className="text-stone-500">
                        <tr>
                            <th className="py-1 font-normal">Kanal</th>
                            {columns.map((c) => (
                                <th key={c.key} className="py-1 text-right font-normal">
                                    {c.label}
                                </th>
                            ))}
                        </tr>
                    </thead>
                    <tbody className="divide-y divide-stone-100">
                        {delivery.map((d) => (
                            <tr key={d.channel}>
                                <td className="py-1">{channelLabels[d.channel]}</td>
                                {columns.map((c) => (
                                    <td key={c.key} className="py-1 text-right tabular-nums">
                                        {c.emailOnly && d.channel !== 'email' ? '–' : d[c.key]}
                                    </td>
                                ))}
                            </tr>
                        ))}
                    </tbody>
                </table>
            )}
        </section>
    );
}
