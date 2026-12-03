import { router } from '@inertiajs/react';
import { Lightbulb, Sparkles } from 'lucide-react';
import { useState } from 'react';

import { useAppAbility } from '../../abilities';
import { formatDateTime } from '../charts/format';
import Badge from '../ui/Badge';
import Button from '../ui/Button';
import Card from '../ui/Card';
import Disclosure from '../ui/Disclosure';
import type { Campaign, Insight, Recommendation } from './types';

const areaLabels: Record<Recommendation['area'], string> = {
    audience: 'Kitle',
    content: 'İçerik',
    timing: 'Zamanlama',
    channel: 'Kanal',
    offer: 'Teklif',
    ab_test: 'A/B testi',
};

// InsightCard shows Claude's latest summary of a sent campaign, earlier ones folded,
// and asks for a summary: sooner than the window, or again later.
export default function InsightCard({
    campaign,
    insights,
    windowEndsAt,
}: {
    campaign: Campaign;
    insights: Insight[];
    windowEndsAt: string;
}) {
    const [latest, ...earlier] = insights;
    const [asking, setAsking] = useState(false);
    const summarizing = campaign.stage === 'summarizing';
    const canEdit = useAppAbility().can('edit', 'Campaign');

    function summarize() {
        router.post(
            `/campaigns/${campaign.id}/summaries`,
            {},
            { preserveScroll: true, onStart: () => setAsking(true), onFinish: () => setAsking(false) },
        );
    }

    return (
        <Card
            tone="ai"
            title={
                <span className="flex items-center gap-2 text-ai-ink">
                    <Sparkles aria-hidden className="size-4" />
                    AI sonuç özeti
                </span>
            }
            actions={
                canEdit && (
                    <Button
                        variant="secondary"
                        size="sm"
                        icon={Sparkles}
                        onClick={summarize}
                        loading={asking || summarizing}
                    >
                        {summarizing ? 'Claude özetliyor…' : latest ? 'Yeniden özetle' : 'Şimdi özetle'}
                    </Button>
                )
            }
        >
            {!latest && !summarizing && (
                <p className="text-sm text-ink-muted">
                    Claude sonuçları ölçüm penceresi dolunca ({formatDateTime(windowEndsAt)}) kendiliğinden özetleyecek.
                    Daha erken bir özet ön değerlendirme olur; etkileşimler bir süre daha gelmeye devam eder.
                </p>
            )}

            {latest && <InsightBody insight={latest} />}

            {earlier.length > 0 && (
                <Disclosure summary={`Önceki özetler (${earlier.length})`}>
                    <div className="flex flex-col gap-6 border-l-2 border-ai/20 pl-4">
                        {earlier.map((insight) => (
                            <InsightBody key={insight.id} insight={insight} />
                        ))}
                    </div>
                </Disclosure>
            )}
        </Card>
    );
}

function InsightBody({ insight }: { insight: Insight }) {
    return (
        <article className="flex flex-col gap-3 text-sm">
            <p className="text-xs text-ink-subtle">
                {formatDateTime(insight.created_at)} ·{' '}
                {insight.source === 'window' ? 'ölçüm penceresi doldu' : 'istek üzerine'}
            </p>
            <p className="max-w-prose leading-relaxed whitespace-pre-line text-ink">{insight.summary}</p>
            {insight.highlights.length > 0 && (
                <ul className="flex list-inside list-disc flex-col gap-1 text-ink-muted marker:text-ai">
                    {insight.highlights.map((h) => (
                        <li key={h}>{h}</li>
                    ))}
                </ul>
            )}
            {insight.recommendations.length > 0 && (
                <div className="grid gap-3 md:grid-cols-2">
                    {insight.recommendations.map((r) => (
                        <div
                            key={r.title}
                            className="flex flex-col gap-1.5 rounded-md border border-line bg-surface p-4"
                        >
                            <div className="flex items-center justify-between gap-2">
                                <p className="flex items-center gap-2 font-semibold">
                                    <Lightbulb aria-hidden className="size-4 shrink-0 text-warning" />
                                    {r.title}
                                </p>
                                <Badge>{areaLabels[r.area]}</Badge>
                            </div>
                            <p className="text-ink-muted">{r.detail}</p>
                        </div>
                    ))}
                </div>
            )}
        </article>
    );
}
