import { Link } from '@inertiajs/react';

import { channelLabels, type Channel } from '../../components/SegmentPreview';
import type { Funnel } from '../../components/campaign/types';
import GroupedBarChart from '../../components/charts/GroupedBarChart';
import TimeSeriesChart from '../../components/charts/TimeSeriesChart';
import { formatMoney, formatNumber, formatPercent } from '../../components/charts/format';
import AppLayout from '../../layouts/AppLayout';

interface Day {
    date: string;
    sent: number;
    delivered: number;
    clicked: number;
    converted: number;
    revenue: number;
}

interface CampaignRow {
    id: number;
    name: string;
    sent_at: string | null;
    channels: Channel[] | null;
    total: Funnel;
}

interface Dashboard {
    days: number;
    campaigns: number;
    total: Funnel;
    channels: Funnel[];
    daily: Day[];
    recent: CampaignRow[];
}

const formatDay = (date: string) =>
    new Date(`${date}T12:00:00Z`).toLocaleDateString('tr-TR', { day: 'numeric', month: 'short' });

// Dashboard sums the campaigns sent in the chosen period. The data is as fresh as the
// page: there is no live stream (design.md §3, Analitik).
export default function Index({ dashboard, periods }: { dashboard: Dashboard; periods: number[] }) {
    const { total } = dashboard;
    const channelRates = [
        { metric: 'İletim', ...rateBy(dashboard.channels, (f) => f.rates.delivery) },
        { metric: 'Tıklama', ...rateBy(dashboard.channels, (f) => f.rates.click) },
        { metric: 'Dönüşüm', ...rateBy(dashboard.channels, (f) => f.rates.conversion) },
        { metric: 'Ret', ...rateBy(dashboard.channels, (f) => f.rates.unsubscribe) },
    ];

    return (
        <AppLayout title="Dashboard">
            <nav className="-mt-3 flex gap-2 text-sm" aria-label="Dönem">
                {periods.map((days) => (
                    <Link
                        key={days}
                        href={`/dashboard?days=${days}`}
                        preserveScroll
                        className={`rounded-full px-3 py-1 ${days === dashboard.days ? 'bg-stone-900 text-white' : 'bg-white text-stone-600 ring-1 ring-stone-200 hover:bg-stone-100'}`}
                    >
                        Son {days} gün
                    </Link>
                ))}
            </nav>

            {dashboard.campaigns === 0 ? (
                <p className="text-sm text-stone-600">Bu dönemde gönderilmiş kampanya yok.</p>
            ) : (
                <>
                    <dl className="grid grid-cols-2 gap-4 sm:grid-cols-4">
                        <Tile label="Kampanya" value={formatNumber(dashboard.campaigns)} />
                        <Tile label="Gönderilen mesaj" value={formatNumber(total.sent)} />
                        <Tile label="İletim" value={formatPercent(total.rates.delivery)} />
                        <Tile label="Açılma (e-posta)" value={formatPercent(total.rates.open)} />
                        <Tile label="Tıklama" value={formatPercent(total.rates.click)} />
                        <Tile label="Dönüşüm" value={formatPercent(total.rates.conversion)} />
                        <Tile label="Gelir" value={formatMoney(total.revenue)} />
                        <Tile label="Abonelikten çıkan" value={formatNumber(total.unsubscribed)} />
                    </dl>

                    <section className="grid gap-6 rounded-lg border border-stone-200 bg-white p-6 lg:grid-cols-2">
                        <figure>
                            <figcaption className="mb-2 text-sm text-stone-600">Günlük gönderim ve iletim</figcaption>
                            <TimeSeriesChart
                                data={dashboard.daily}
                                x="date"
                                lines={[
                                    { key: 'sent', label: 'Gönderildi' },
                                    { key: 'delivered', label: 'İletildi' },
                                ]}
                                formatX={formatDay}
                            />
                        </figure>
                        <figure>
                            <figcaption className="mb-2 text-sm text-stone-600">Günlük tıklama ve dönüşüm</figcaption>
                            <TimeSeriesChart
                                data={dashboard.daily}
                                x="date"
                                lines={[
                                    { key: 'clicked', label: 'Tıklandı' },
                                    { key: 'converted', label: 'Dönüşüm' },
                                ]}
                                formatX={formatDay}
                            />
                        </figure>
                        <figure>
                            <figcaption className="mb-2 text-sm text-stone-600">Günlük gelir</figcaption>
                            <TimeSeriesChart
                                data={dashboard.daily}
                                x="date"
                                lines={[{ key: 'revenue', label: 'Gelir' }]}
                                formatX={formatDay}
                                formatY={formatMoney}
                            />
                        </figure>
                        <figure>
                            <figcaption className="mb-2 text-sm text-stone-600">Kanal karşılaştırması</figcaption>
                            <GroupedBarChart
                                data={channelRates}
                                category="metric"
                                bars={dashboard.channels.map((c) => ({
                                    key: c.channel ?? '',
                                    label: c.channel ? channelLabels[c.channel] : '',
                                }))}
                                format={(v) => formatPercent(v)}
                            />
                        </figure>
                    </section>

                    <section className="rounded-lg border border-stone-200 bg-white p-6">
                        <h2 className="mb-3 font-medium">Son gönderilen kampanyalar</h2>
                        <table className="w-full text-left text-sm">
                            <thead className="text-stone-500">
                                <tr>
                                    <th className="py-1 font-normal">Kampanya</th>
                                    <th className="py-1 font-normal">Gönderim</th>
                                    <th className="py-1 text-right font-normal">Gönderildi</th>
                                    <th className="py-1 text-right font-normal">İletim</th>
                                    <th className="py-1 text-right font-normal">Tıklama</th>
                                    <th className="py-1 text-right font-normal">Dönüşüm</th>
                                    <th className="py-1 text-right font-normal">Gelir</th>
                                </tr>
                            </thead>
                            <tbody className="divide-y divide-stone-100 tabular-nums">
                                {dashboard.recent.map((c) => (
                                    <tr key={c.id}>
                                        <td className="py-1">
                                            <Link
                                                href={`/campaigns/${c.id}`}
                                                className="underline-offset-2 hover:underline"
                                            >
                                                {c.name}
                                            </Link>
                                            <span className="ml-2 text-xs text-stone-500">
                                                {(c.channels ?? []).map((ch) => channelLabels[ch]).join(' + ')}
                                            </span>
                                        </td>
                                        <td className="py-1 text-stone-600">
                                            {c.sent_at
                                                ? new Date(c.sent_at).toLocaleString('tr-TR', {
                                                      timeZone: 'Europe/Istanbul',
                                                      dateStyle: 'short',
                                                      timeStyle: 'short',
                                                  })
                                                : '–'}
                                        </td>
                                        <td className="py-1 text-right">{formatNumber(c.total.sent)}</td>
                                        <td className="py-1 text-right">{formatPercent(c.total.rates.delivery)}</td>
                                        <td className="py-1 text-right">{formatPercent(c.total.rates.click)}</td>
                                        <td className="py-1 text-right">{formatPercent(c.total.rates.conversion)}</td>
                                        <td className="py-1 text-right">{formatMoney(c.total.revenue)}</td>
                                    </tr>
                                ))}
                            </tbody>
                        </table>
                    </section>
                </>
            )}
        </AppLayout>
    );
}

function rateBy(channels: Funnel[], rate: (f: Funnel) => number) {
    return Object.fromEntries(channels.map((c) => [c.channel ?? '', rate(c)]));
}

function Tile({ label, value }: { label: string; value: string }) {
    return (
        <div className="rounded-lg border border-stone-200 bg-white px-4 py-3">
            <dt className="text-xs text-stone-500">{label}</dt>
            <dd className="text-2xl font-semibold tabular-nums">{value}</dd>
        </div>
    );
}
