import { Link } from '@inertiajs/react';
import {
    Banknote,
    Inbox,
    MailOpen,
    Megaphone,
    MousePointerClick,
    Plus,
    Send,
    ShoppingCart,
    Truck,
    UserMinus,
} from 'lucide-react';

import { Can } from '../../abilities';
import { channelLabels, type Channel } from '../../components/SegmentPreview';
import type { Funnel } from '../../components/campaign/types';
import GroupedBarChart from '../../components/charts/GroupedBarChart';
import TimeSeriesChart from '../../components/charts/TimeSeriesChart';
import { formatDateTime, formatMoney, formatNumber, formatPercent } from '../../components/charts/format';
import { buttonClass } from '../../components/ui/Button';
import Card from '../../components/ui/Card';
import EmptyState from '../../components/ui/EmptyState';
import Stat from '../../components/ui/Stat';
import Table, { td, tdNum, th, thNum } from '../../components/ui/Table';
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
        <AppLayout
            title="Dashboard"
            description="Seçilen dönemde gönderilen kampanyaların toplamı."
            actions={
                <nav
                    aria-label="Dönem"
                    className="inline-flex rounded-md border border-line bg-surface p-0.5 shadow-xs"
                >
                    {periods.map((days) => {
                        const active = days === dashboard.days;
                        return (
                            <Link
                                key={days}
                                href={`/dashboard?days=${days}`}
                                preserveScroll
                                aria-current={active ? 'page' : undefined}
                                className={`rounded px-3 py-1.5 text-sm font-medium transition-colors duration-150 ${
                                    active ? 'bg-primary-soft text-primary-ink' : 'text-ink-muted hover:text-ink'
                                }`}
                            >
                                Son {days} gün
                            </Link>
                        );
                    })}
                </nav>
            }
        >
            {dashboard.campaigns === 0 ? (
                <EmptyState
                    icon={Inbox}
                    title="Bu dönemde gönderilmiş kampanya yok"
                    action={
                        <Can I="create" a="Campaign">
                            <Link href="/campaigns/create" className={buttonClass('primary')}>
                                <Plus aria-hidden className="size-4" />
                                Yeni kampanya
                            </Link>
                        </Can>
                    }
                >
                    Daha uzun bir dönem seçin ya da doğal dille bir brief yazarak ilk kampanyayı başlatın.
                </EmptyState>
            ) : (
                <>
                    <dl className="grid grid-cols-2 gap-3 md:grid-cols-4">
                        <Stat size="lg" icon={Megaphone} label="Kampanya" value={formatNumber(dashboard.campaigns)} />
                        <Stat size="lg" icon={Send} label="Gönderilen mesaj" value={formatNumber(total.sent)} />
                        <Stat size="lg" icon={Truck} label="İletim" value={formatPercent(total.rates.delivery)} />
                        <Stat
                            size="lg"
                            icon={MailOpen}
                            label="Açılma (e-posta)"
                            value={formatPercent(total.rates.open)}
                        />
                        <Stat
                            size="lg"
                            icon={MousePointerClick}
                            label="Tıklama"
                            value={formatPercent(total.rates.click)}
                        />
                        <Stat
                            size="lg"
                            icon={ShoppingCart}
                            label="Dönüşüm"
                            value={formatPercent(total.rates.conversion)}
                        />
                        <Stat size="lg" icon={Banknote} label="Gelir" value={formatMoney(total.revenue)} />
                        <Stat
                            size="lg"
                            icon={UserMinus}
                            label="Abonelikten çıkan"
                            value={formatNumber(total.unsubscribed)}
                        />
                    </dl>

                    <div className="grid gap-6 lg:grid-cols-2">
                        <Card title="Günlük gönderim ve iletim">
                            <TimeSeriesChart
                                data={dashboard.daily}
                                x="date"
                                lines={[
                                    { key: 'sent', label: 'Gönderildi' },
                                    { key: 'delivered', label: 'İletildi' },
                                ]}
                                formatX={formatDay}
                            />
                        </Card>
                        <Card title="Günlük tıklama ve dönüşüm">
                            <TimeSeriesChart
                                data={dashboard.daily}
                                x="date"
                                lines={[
                                    { key: 'clicked', label: 'Tıklandı' },
                                    { key: 'converted', label: 'Dönüşüm' },
                                ]}
                                formatX={formatDay}
                            />
                        </Card>
                        <Card title="Günlük gelir">
                            <TimeSeriesChart
                                data={dashboard.daily}
                                x="date"
                                lines={[{ key: 'revenue', label: 'Gelir' }]}
                                formatX={formatDay}
                                formatY={formatMoney}
                            />
                        </Card>
                        <Card title="Kanal karşılaştırması">
                            <GroupedBarChart
                                data={channelRates}
                                category="metric"
                                bars={dashboard.channels.map((c) => ({
                                    key: c.channel ?? '',
                                    label: c.channel ? channelLabels[c.channel] : '',
                                }))}
                                format={(v) => formatPercent(v)}
                            />
                        </Card>
                    </div>

                    <Card
                        title="Son gönderilen kampanyalar"
                        actions={
                            <Link
                                href="/campaigns"
                                className="text-sm font-medium text-primary-ink underline-offset-2 hover:underline"
                            >
                                Bütün kampanyalar
                            </Link>
                        }
                    >
                        <Table
                            head={
                                <>
                                    <th className={th}>Kampanya</th>
                                    <th className={th}>Gönderim</th>
                                    <th className={thNum}>Gönderildi</th>
                                    <th className={thNum}>İletim</th>
                                    <th className={thNum}>Tıklama</th>
                                    <th className={thNum}>Dönüşüm</th>
                                    <th className={thNum}>Gelir</th>
                                </>
                            }
                        >
                            {dashboard.recent.map((c) => (
                                <tr key={c.id} className="hover:bg-canvas">
                                    <td className={td}>
                                        <Link
                                            href={`/campaigns/${c.id}`}
                                            className="font-medium underline-offset-2 hover:text-primary-ink hover:underline"
                                        >
                                            {c.name}
                                        </Link>
                                        <span className="block text-xs text-ink-subtle">
                                            {(c.channels ?? []).map((ch) => channelLabels[ch]).join(' + ')}
                                        </span>
                                    </td>
                                    <td className={`${td} whitespace-nowrap text-ink-muted tabular-nums`}>
                                        {c.sent_at ? formatDateTime(c.sent_at, 'short') : '–'}
                                    </td>
                                    <td className={tdNum}>{formatNumber(c.total.sent)}</td>
                                    <td className={tdNum}>{formatPercent(c.total.rates.delivery)}</td>
                                    <td className={tdNum}>{formatPercent(c.total.rates.click)}</td>
                                    <td className={tdNum}>{formatPercent(c.total.rates.conversion)}</td>
                                    <td className={tdNum}>{formatMoney(c.total.revenue)}</td>
                                </tr>
                            ))}
                        </Table>
                    </Card>
                </>
            )}
        </AppLayout>
    );
}

function rateBy(channels: Funnel[], rate: (f: Funnel) => number) {
    return Object.fromEntries(channels.map((c) => [c.channel ?? '', rate(c)]));
}
