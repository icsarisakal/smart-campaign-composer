import GroupedBarChart from '../charts/GroupedBarChart';
import TimeSeriesChart from '../charts/TimeSeriesChart';
import { formatBucket, formatMoney, formatNumber, formatPercent } from '../charts/format';
import type { ABTest, Funnel, Results } from './types';

const channelLabels = { sms: 'SMS', email: 'E-posta' } as const;

function funnelLabel(f: Funnel) {
    const channel = f.channel ? channelLabels[f.channel] : 'Toplam';
    return f.variant && f.channel === 'email' ? `${channel} ${f.variant}` : channel;
}

// ResultsPanel shows a sent campaign's results: headline figures, the funnel per
// channel and variant, the A/B comparison and the timeline. Counts are as fresh as
// the page; events keep arriving for a while after sending.
export default function ResultsPanel({ results }: { results: Results }) {
    const { report, timeline } = results;
    const total = report.total;
    const variants = report.funnels.length > report.channels.length;
    const rows = variants ? report.funnels : report.channels;

    return (
        <section className="flex flex-col gap-6 rounded-lg border border-stone-200 bg-white p-6">
            <h2 className="font-medium">Sonuçlar</h2>

            <dl className="grid grid-cols-2 gap-4 sm:grid-cols-3 lg:grid-cols-6">
                <Tile
                    label="Gönderildi"
                    value={formatNumber(total.sent)}
                    note={`${formatNumber(total.messages)} mesajdan`}
                />
                <Tile
                    label="İletim"
                    value={formatPercent(total.rates.delivery)}
                    note={`${formatNumber(total.delivered)} iletildi`}
                />
                <Tile
                    label="Açılma (e-posta)"
                    value={formatPercent(total.rates.open)}
                    note={`${formatNumber(total.opened)} açıldı`}
                />
                <Tile
                    label="Tıklama"
                    value={formatPercent(total.rates.click)}
                    note={`${formatNumber(total.clicked)} tık`}
                />
                <Tile
                    label="Dönüşüm"
                    value={formatPercent(total.rates.conversion)}
                    note={`${formatNumber(total.converted)} dönüşüm`}
                />
                <Tile
                    label="Gelir"
                    value={formatMoney(total.revenue)}
                    note={`${formatNumber(total.unsubscribed)} abonelikten çıktı`}
                />
            </dl>

            <div className="overflow-x-auto">
                <table className="w-full text-left text-sm">
                    <thead className="text-stone-500">
                        <tr>
                            <th className="py-1 font-normal">Kanal</th>
                            <th className="py-1 text-right font-normal">Mesaj</th>
                            <th className="py-1 text-right font-normal">Atlandı</th>
                            <th className="py-1 text-right font-normal">Gönderildi</th>
                            <th className="py-1 text-right font-normal">İletim</th>
                            <th className="py-1 text-right font-normal">Açılma</th>
                            <th className="py-1 text-right font-normal">Tıklama</th>
                            <th className="py-1 text-right font-normal">Dönüşüm</th>
                            <th className="py-1 text-right font-normal">Ret</th>
                            <th className="py-1 text-right font-normal">Gelir</th>
                        </tr>
                    </thead>
                    <tbody className="divide-y divide-stone-100 tabular-nums">
                        {rows.map((f) => (
                            <tr key={funnelLabel(f)}>
                                <td className="py-1">{funnelLabel(f)}</td>
                                <td className="py-1 text-right">{formatNumber(f.messages)}</td>
                                <td className="py-1 text-right">{formatNumber(f.skipped)}</td>
                                <td className="py-1 text-right">{formatNumber(f.sent)}</td>
                                <td className="py-1 text-right">{formatPercent(f.rates.delivery)}</td>
                                <td className="py-1 text-right">{formatPercent(f.rates.open)}</td>
                                <td className="py-1 text-right">{formatPercent(f.rates.click)}</td>
                                <td className="py-1 text-right">{formatPercent(f.rates.conversion)}</td>
                                <td className="py-1 text-right">{formatPercent(f.rates.unsubscribe)}</td>
                                <td className="py-1 text-right">{formatMoney(f.revenue)}</td>
                            </tr>
                        ))}
                    </tbody>
                </table>
                <p className="mt-2 text-xs text-stone-500">
                    İletim gönderilenlere, diğer oranlar iletilenlere göre. Gelir sağlayıcının bildirdiği dönüşüm
                    tutarlarıdır.
                </p>
            </div>

            {report.ab_test && <ABTestCard test={report.ab_test} />}

            {timeline.points.length > 1 && (
                <div className="grid gap-6 lg:grid-cols-2">
                    <figure>
                        <figcaption className="mb-2 text-sm text-stone-600">İletilen mesajlar</figcaption>
                        <TimeSeriesChart
                            data={timeline.points}
                            x="at"
                            lines={[{ key: 'delivered', label: 'İletildi' }]}
                            formatX={(at) => formatBucket(at, timeline.bucket_seconds)}
                        />
                    </figure>
                    <figure>
                        <figcaption className="mb-2 text-sm text-stone-600">Etkileşim</figcaption>
                        <TimeSeriesChart
                            data={timeline.points}
                            x="at"
                            lines={[
                                { key: 'opened', label: 'Açıldı' },
                                { key: 'clicked', label: 'Tıklandı' },
                                { key: 'converted', label: 'Dönüşüm' },
                            ]}
                            formatX={(at) => formatBucket(at, timeline.bucket_seconds)}
                        />
                    </figure>
                </div>
            )}
        </section>
    );
}

function Tile({ label, value, note }: { label: string; value: string; note: string }) {
    return (
        <div className="rounded-md border border-stone-100 bg-stone-50 px-3 py-2">
            <dt className="text-xs text-stone-500">{label}</dt>
            <dd className="text-xl font-semibold tabular-nums">{value}</dd>
            <dd className="text-xs text-stone-500">{note}</dd>
        </div>
    );
}

function verdict(name: string, c: ABTest['click'], enough: boolean) {
    if (c.winner) {
        return `${name}: ${c.winner} varyantı kazandı (p = ${c.p_value.toFixed(3)}).`;
    }
    if (c.significant && !enough) {
        return `${name}: fark anlamlı görünüyor ama her varyantta en az 100 iletim gerekiyor.`;
    }
    return `${name}: fark henüz anlamlı değil (p = ${c.p_value.toFixed(2)}).`;
}

function ABTestCard({ test }: { test: ABTest }) {
    const data = [
        { metric: 'Tıklama', A: test.click.a, B: test.click.b },
        { metric: 'Dönüşüm', A: test.conversion.a, B: test.conversion.b },
    ];

    return (
        <div className="grid gap-4 rounded-md border border-stone-100 p-4 lg:grid-cols-2">
            <div className="flex flex-col gap-2 text-sm">
                <h3 className="font-medium">A/B testi</h3>
                <p className="text-stone-600">
                    İletilen: A {formatNumber(test.delivered_a)}, B {formatNumber(test.delivered_b)}. İki oranlı
                    z-testi, eşik p &lt; 0,05.
                </p>
                <p>{verdict('Tıklama', test.click, test.enough)}</p>
                <p>{verdict('Dönüşüm', test.conversion, test.enough)}</p>
            </div>
            <GroupedBarChart
                data={data}
                category="metric"
                bars={[
                    { key: 'A', label: 'Varyant A' },
                    { key: 'B', label: 'Varyant B' },
                ]}
                format={(v) => formatPercent(v)}
            />
        </div>
    );
}
