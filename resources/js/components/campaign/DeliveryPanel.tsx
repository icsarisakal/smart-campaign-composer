import { formatNumber } from '../charts/format';
import Card from '../ui/Card';
import Table, { td, tdNum, th, thNum } from '../ui/Table';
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
    const sending = campaign.stage === 'sending';

    return (
        <Card
            title="Gönderim"
            actions={
                <span className="text-sm text-ink-muted tabular-nums">
                    {sending
                        ? `${formatNumber(done)} / ${formatNumber(total)} işlendi`
                        : `${formatNumber(total)} mesaj`}
                </span>
            }
        >
            {sending && (
                <div
                    role="progressbar"
                    aria-label="Gönderim ilerlemesi"
                    aria-valuenow={percent}
                    aria-valuemin={0}
                    aria-valuemax={100}
                    className="h-2 overflow-hidden rounded-full bg-subtle"
                >
                    <div
                        className="h-full w-full origin-left bg-info transition-transform duration-500"
                        style={{ transform: `scaleX(${percent / 100})` }}
                    />
                </div>
            )}

            {total === 0 ? (
                <p className="text-sm text-ink-muted">Gönderim anında ulaşılabilir alıcı kalmadı.</p>
            ) : (
                <Table
                    head={
                        <>
                            <th className={th}>Kanal</th>
                            {columns.map((c) => (
                                <th key={c.key} className={thNum}>
                                    {c.label}
                                </th>
                            ))}
                        </>
                    }
                >
                    {delivery.map((d) => (
                        <tr key={d.channel}>
                            <td className={`${td} font-medium`}>{channelLabels[d.channel]}</td>
                            {columns.map((c) => (
                                <td
                                    key={c.key}
                                    className={`${tdNum} ${c.key === 'failed' && d.failed > 0 ? 'font-medium text-danger-ink' : ''}`}
                                >
                                    {c.emailOnly && d.channel !== 'email' ? '–' : formatNumber(d[c.key])}
                                </td>
                            ))}
                        </tr>
                    ))}
                </Table>
            )}
        </Card>
    );
}
