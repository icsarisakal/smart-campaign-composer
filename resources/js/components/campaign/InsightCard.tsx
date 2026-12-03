import { router } from '@inertiajs/react';

import type { Campaign, Insight, Recommendation } from './types';

const areaLabels: Record<Recommendation['area'], string> = {
    audience: 'Kitle',
    content: 'İçerik',
    timing: 'Zamanlama',
    channel: 'Kanal',
    offer: 'Teklif',
    ab_test: 'A/B testi',
};

const istanbul = (at: string) =>
    new Date(at).toLocaleString('tr-TR', { timeZone: 'Europe/Istanbul', dateStyle: 'medium', timeStyle: 'short' });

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
    const summarizing = campaign.stage === 'summarizing';

    function summarize() {
        router.post(`/campaigns/${campaign.id}/summaries`, {}, { preserveScroll: true });
    }

    return (
        <section className="flex flex-col gap-4 rounded-lg border border-stone-200 bg-white p-6">
            <div className="flex flex-wrap items-center justify-between gap-3">
                <h2 className="font-medium">AI sonuç özeti</h2>
                <button
                    type="button"
                    onClick={summarize}
                    disabled={summarizing}
                    className="rounded-md bg-stone-900 px-3 py-1.5 text-sm text-white hover:bg-stone-700 disabled:opacity-40"
                >
                    {summarizing ? 'Claude özetliyor…' : latest ? 'Yeniden özetle' : 'Şimdi özetle'}
                </button>
            </div>

            {!latest && !summarizing && (
                <p className="text-sm text-stone-600">
                    Claude sonuçları ölçüm penceresi dolunca ({istanbul(windowEndsAt)}) kendiliğinden özetleyecek. Daha
                    erken bir özet ön değerlendirme olur; etkileşimler bir süre daha gelmeye devam eder.
                </p>
            )}

            {latest && <InsightBody insight={latest} />}

            {earlier.length > 0 && (
                <details className="text-sm">
                    <summary className="cursor-pointer text-stone-500">Önceki özetler ({earlier.length})</summary>
                    <div className="mt-3 flex flex-col gap-6">
                        {earlier.map((insight) => (
                            <InsightBody key={insight.id} insight={insight} />
                        ))}
                    </div>
                </details>
            )}
        </section>
    );
}

function InsightBody({ insight }: { insight: Insight }) {
    return (
        <article className="flex flex-col gap-3 text-sm">
            <p className="text-xs text-stone-500">
                {istanbul(insight.created_at)} ·{' '}
                {insight.source === 'window' ? 'ölçüm penceresi doldu' : 'istek üzerine'}
            </p>
            <p className="leading-relaxed whitespace-pre-line">{insight.summary}</p>
            {insight.highlights.length > 0 && (
                <ul className="list-inside list-disc text-stone-700">
                    {insight.highlights.map((h) => (
                        <li key={h}>{h}</li>
                    ))}
                </ul>
            )}
            {insight.recommendations.length > 0 && (
                <div className="grid gap-3 md:grid-cols-2">
                    {insight.recommendations.map((r) => (
                        <div key={r.title} className="rounded-md border border-stone-100 bg-stone-50 p-3">
                            <p className="text-xs text-stone-500">{areaLabels[r.area]}</p>
                            <p className="font-medium">{r.title}</p>
                            <p className="mt-1 text-stone-700">{r.detail}</p>
                        </div>
                    ))}
                </div>
            )}
        </article>
    );
}
