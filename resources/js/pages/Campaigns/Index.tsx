import { Link } from '@inertiajs/react';
import { CalendarClock, ChevronRight, Megaphone, Plus } from 'lucide-react';

import { Can } from '../../abilities';
import { channelLabels, type Channel } from '../../components/SegmentPreview';
import { StageBadge } from '../../components/campaign/StatusBadges';
import type { Stage } from '../../components/campaign/types';
import { formatDateTime } from '../../components/charts/format';
import { buttonClass } from '../../components/ui/Button';
import { cardClass } from '../../components/ui/Card';
import EmptyState from '../../components/ui/EmptyState';
import AppLayout from '../../layouts/AppLayout';

interface Summary {
    id: number;
    name: string;
    stage: Stage;
    channels: Channel[] | null;
    scheduled_at: string | null;
    created_at: string;
}

export default function Index({ campaigns }: { campaigns: Summary[] }) {
    const newCampaign = (
        <Can I="create" a="Campaign">
            <Link href="/campaigns/create" className={buttonClass('primary')}>
                <Plus aria-hidden className="size-4" />
                Yeni kampanya
            </Link>
        </Can>
    );

    return (
        <AppLayout title="Kampanyalar" actions={campaigns.length > 0 && newCampaign}>
            {campaigns.length === 0 ? (
                <EmptyState icon={Megaphone} title="Henüz kampanya yok" action={newCampaign}>
                    Ne istediğinizi doğal dille yazın; Claude planı, hedef kitleyi ve içeriği hazırlasın.
                </EmptyState>
            ) : (
                <ul className={`${cardClass} divide-y divide-line overflow-hidden`}>
                    {campaigns.map((c) => (
                        <li key={c.id}>
                            <Link
                                href={`/campaigns/${c.id}`}
                                className="group flex items-center gap-4 px-5 py-4 transition-colors duration-150 hover:bg-canvas sm:px-6"
                            >
                                <div className="flex min-w-0 flex-1 flex-col gap-1">
                                    <p className="truncate font-medium group-hover:text-primary-ink" title={c.name}>
                                        {c.name}
                                    </p>
                                    <p className="text-xs text-ink-subtle">
                                        {(c.channels ?? []).map((ch) => channelLabels[ch]).join(' + ') ||
                                            'Kanal henüz yok'}{' '}
                                        · {formatDateTime(c.created_at, 'short')}
                                    </p>
                                </div>
                                <div className="flex shrink-0 flex-col items-end gap-1 sm:flex-row sm:items-center sm:gap-4">
                                    {c.scheduled_at && (
                                        <span className="flex items-center gap-1.5 text-xs text-ink-muted tabular-nums">
                                            <CalendarClock aria-hidden className="size-3.5" />
                                            {formatDateTime(c.scheduled_at, 'short')}
                                        </span>
                                    )}
                                    <StageBadge stage={c.stage} />
                                </div>
                                <ChevronRight aria-hidden className="size-4 shrink-0 text-ink-subtle" />
                            </Link>
                        </li>
                    ))}
                </ul>
            )}
        </AppLayout>
    );
}
