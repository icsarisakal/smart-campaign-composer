import { FlaskConical } from 'lucide-react';

import GroupedBarChart from '../charts/GroupedBarChart';
import TimeSeriesChart from '../charts/TimeSeriesChart';
import { formatBucket, formatMoney, formatNumber, formatPercent } from '../charts/format';
import Card from '../ui/Card';
import Stat from '../ui/Stat';
import Table, { td, tdNum, th, thNum } from '../ui/Table';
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
        <Card title="Sonuçlar">
            <dl className="grid grid-cols-2 gap-3 sm:grid-cols-3 xl:grid-cols-6">
                <Stat
                    label="Gönderildi"
                    value={formatNumber(total.sent)}
                    note={`${formatNumber(total.messages)} mesajdan`}
                />
                <Stat
                    label="İletim"
                    value={formatPercent(total.rates.delivery)}
                    note={`${formatNumber(total.delivered)} iletildi`}
                />
                <Stat
                    label="Açılma (e-posta)"
                    value={formatPercent(total.rates.open)}
                    note={`${formatNumber(total.opened)} açıldı`}
                />
                <Stat
                    label="Tıklama"
                    value={formatPercent(total.rates.click)}
                    note={`${formatNumber(total.clicked)} tık`}
                />
                <Stat
                    label="Dönüşüm"
                    value={formatPercent(total.rates.conversion)}
                    note={`${formatNumber(total.converted)} dönüşüm`}
                />
                <Stat
                    label="Gelir"
                    value={formatMoney(total.revenue)}
                    note={`${formatNumber(total.unsubscribed)} abonelikten çıktı`}
                />
            </dl>

            <div className="flex flex-col gap-2">
                <Table
                    head={
                        <>
                            <th className={th}>Kanal</th>
                            <th className={thNum}>Mesaj</th>
                            <th className={thNum}>Atlandı</th>
                            <th className={thNum}>Gönderildi</th>
                            <th className={thNum}>İletim</th>
                            <th className={thNum}>Açılma</th>
                            <th className={thNum}>Tıklama</th>
                            <th className={thNum}>Dönüşüm</th>
                            <th className={thNum}>Ret</th>
                            <th className={thNum}>Gelir</th>
                        </>
                    }
                >
                    {rows.map((f) => (
                        <tr key={funnelLabel(f)}>
                            <td className={`${td} font-medium`}>{funnelLabel(f)}</td>
                            <td className={tdNum}>{formatNumber(f.messages)}</td>
                            <td className={tdNum}>{formatNumber(f.skipped)}</td>
                            <td className={tdNum}>{formatNumber(f.sent)}</td>
                            <td className={tdNum}>{formatPercent(f.rates.delivery)}</td>
                            <td className={tdNum}>{formatPercent(f.rates.open)}</td>
                            <td className={tdNum}>{formatPercent(f.rates.click)}</td>
                            <td className={tdNum}>{formatPercent(f.rates.conversion)}</td>
                            <td className={tdNum}>{formatPercent(f.rates.unsubscribe)}</td>
                            <td className={tdNum}>{formatMoney(f.revenue)}</td>
                        </tr>
                    ))}
                </Table>
                <p className="text-xs text-ink-subtle">
                    İletim gönderilenlere, diğer oranlar iletilenlere göre. Gelir sağlayıcının bildirdiği dönüşüm
                    tutarlarıdır.
                </p>
            </div>

            {report.ab_test && <ABTestCard test={report.ab_test} />}

            {timeline.points.length > 1 && (
                <div className="grid gap-6 lg:grid-cols-2">
                    <figure className="flex flex-col gap-2">
                        <figcaption className="text-sm font-medium text-ink-muted">İletilen mesajlar</figcaption>
                        <TimeSeriesChart
                            data={timeline.points}
                            x="at"
                            lines={[{ key: 'delivered', label: 'İletildi' }]}
                            formatX={(at) => formatBucket(at, timeline.bucket_seconds)}
                        />
                    </figure>
                    <figure className="flex flex-col gap-2">
                        <figcaption className="text-sm font-medium text-ink-muted">Etkileşim</figcaption>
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
        </Card>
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
        <div className="grid gap-4 rounded-md border border-line bg-canvas p-4 lg:grid-cols-2">
            <div className="flex flex-col gap-2 text-sm">
                <h3 className="flex items-center gap-2 font-semibold">
                    <FlaskConical aria-hidden className="size-4 text-ink-subtle" />
                    A/B testi
                </h3>
                <p className="text-ink-muted">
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
