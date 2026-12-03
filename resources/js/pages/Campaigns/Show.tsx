import { router, useForm, usePoll } from '@inertiajs/react';
import { useEffect, useRef, useState } from 'react';

import { EmailCard, SmsCard } from '../../components/campaign/ContentCards';
import DeliveryPanel from '../../components/campaign/DeliveryPanel';
import InsightCard from '../../components/campaign/InsightCard';
import PlanCard from '../../components/campaign/PlanCard';
import ResultsPanel from '../../components/campaign/ResultsPanel';
import SchedulePanel from '../../components/campaign/SchedulePanel';
import SegmentCard from '../../components/campaign/SegmentCard';
import Timeline, { type ActivityLine } from '../../components/campaign/Timeline';
import {
    partLabels,
    stageLabels,
    type Call,
    type Campaign,
    type ChannelDelivery,
    type Content,
    type Part,
    type Plan,
    type Question,
    type Results,
    type SegmentView,
} from '../../components/campaign/types';
import AppLayout from '../../layouts/AppLayout';

interface Props {
    campaign: Campaign;
    plan: Plan | null;
    questions: { questions: Question[] } | null;
    segment: SegmentView | null;
    parts: Part[] | null;
    contents: Content[];
    missing: string[] | null;
    calls: Call[];
    delivery: ChannelDelivery[] | null;
    results: Results | null;
    timeline: ActivityLine[];
    polling: boolean;
}

export default function Show({
    campaign,
    plan,
    questions,
    segment,
    parts,
    contents,
    missing,
    calls,
    delivery,
    results,
    timeline,
    polling,
}: Props) {
    const { start, stop } = usePoll(2000, {}, { autoStart: false });
    const [nudged, setNudged] = useState(false);
    const nudgeTimer = useRef<ReturnType<typeof setTimeout>>(undefined);

    useEffect(() => {
        if (polling || nudged) {
            start();
        } else {
            stop();
        }
    }, [polling, nudged, start, stop]);

    // The workflow applies commands a moment after the request; poll briefly to show it.
    function nudge() {
        setNudged(true);
        clearTimeout(nudgeTimer.current);
        nudgeTimer.current = setTimeout(() => setNudged(false), 8000);
    }

    const editable = campaign.status === 'draft' && campaign.stage !== 'generating' && campaign.stage !== 'clarifying';
    const contentByPart = new Map(contents.map((c) => [c.part, c]));

    return (
        <AppLayout title={campaign.name}>
            <div className="-mt-3 flex flex-wrap items-center gap-3 text-sm">
                <span className="rounded bg-stone-900 px-2 py-0.5 text-white">{stageLabels[campaign.stage]}</span>
                {polling && (
                    <span className="animate-pulse text-stone-500">
                        {campaign.stage === 'sending'
                            ? 'Gönderiliyor…'
                            : campaign.stage === 'summarizing'
                              ? 'Claude özetliyor…'
                              : 'Claude yazıyor…'}
                    </span>
                )}
                <details>
                    <summary className="cursor-pointer text-stone-500">Brief</summary>
                    <p className="mt-2 max-w-3xl whitespace-pre-line text-stone-700">{campaign.brief}</p>
                </details>
            </div>

            {campaign.last_error && (
                <div className="flex flex-wrap items-center justify-between gap-3 rounded-md border border-red-200 bg-red-50 px-4 py-3 text-sm text-red-800">
                    <p className="whitespace-pre-line">{campaign.last_error}</p>
                    {campaign.can_retry && (
                        <button
                            type="button"
                            onClick={() => router.post(`/campaigns/${campaign.id}/retry`, {}, { preserveScroll: true })}
                            className="rounded-md bg-red-700 px-3 py-1.5 text-white hover:bg-red-600"
                        >
                            Tekrar dene
                        </button>
                    )}
                </div>
            )}

            {results ? (
                <>
                    <InsightCard
                        campaign={campaign}
                        insights={results.insights}
                        windowEndsAt={results.window_ends_at}
                    />
                    <ResultsPanel results={results} />
                </>
            ) : (
                delivery && <DeliveryPanel campaign={campaign} delivery={delivery} />
            )}

            {questions && <Clarify campaignId={campaign.id} questions={questions.questions} />}

            {campaign.stage === 'generating' && (
                <Progress plan={plan} segment={segment} parts={parts ?? []} contents={contentByPart} />
            )}

            {plan && (
                <PlanCard key={`plan-${campaign.plan_version}`} campaign={campaign} plan={plan} editable={editable} />
            )}
            {segment && (
                <SegmentCard key={segment.definition} campaign={campaign} segment={segment} editable={editable} />
            )}

            <div className="grid gap-6 xl:grid-cols-2">
                {(parts ?? []).map((part) => {
                    const content = contentByPart.get(part);
                    if (!content) {
                        return campaign.stage === 'generating' ? null : (
                            <MissingContent key={part} campaignId={campaign.id} part={part} editable={editable} />
                        );
                    }
                    return part === 'sms' ? (
                        <SmsCard
                            key={`${part}-${content.version}`}
                            campaignId={campaign.id}
                            content={content}
                            editable={editable}
                        />
                    ) : (
                        <EmailCard
                            key={`${part}-${content.version}`}
                            campaignId={campaign.id}
                            content={content}
                            editable={editable}
                        />
                    );
                })}
            </div>

            {plan && <SchedulePanel campaign={campaign} missing={missing ?? []} onCommand={nudge} />}

            <Timeline campaignId={campaign.id} lines={timeline} />

            <AiCalls calls={calls} />
        </AppLayout>
    );
}

function Clarify({ campaignId, questions }: { campaignId: number; questions: Question[] }) {
    const form = useForm({ answers: questions.map((q) => ({ question_id: q.id, question: q.question, answer: '' })) });

    function submit(event: React.FormEvent) {
        event.preventDefault();
        form.post(`/campaigns/${campaignId}/answers`, { preserveScroll: true });
    }

    return (
        <form onSubmit={submit} className="flex flex-col gap-4 rounded-lg border border-amber-200 bg-amber-50 p-6">
            <h2 className="font-medium">Claude&apos;un soruları</h2>
            {questions.map((q, i) => (
                <label key={q.id} className="grid gap-1 text-sm">
                    <span className="font-medium">{q.question}</span>
                    <span className="text-xs text-stone-600">{q.reason}</span>
                    <textarea
                        rows={2}
                        value={form.data.answers[i].answer}
                        onChange={(e) =>
                            form.setData(
                                'answers',
                                form.data.answers.map((a, j) => (j === i ? { ...a, answer: e.target.value } : a)),
                            )
                        }
                        className="w-full rounded-md border border-stone-300 bg-white px-3 py-2"
                    />
                </label>
            ))}
            {Object.values(form.errors).map((error) => (
                <p key={error} className="text-sm text-red-600">
                    {error}
                </p>
            ))}
            <div>
                <button
                    type="submit"
                    disabled={form.processing}
                    className="rounded-md bg-stone-900 px-4 py-2 text-sm text-white hover:bg-stone-700"
                >
                    Cevapla
                </button>
            </div>
        </form>
    );
}

function Progress({
    plan,
    segment,
    parts,
    contents,
}: {
    plan: Plan | null;
    segment: SegmentView | null;
    parts: Part[];
    contents: Map<Part, Content>;
}) {
    const steps = [
        { label: 'Plan', done: plan !== null },
        { label: 'Segment', done: segment !== null },
        ...parts.map((part) => ({ label: partLabels[part], done: contents.has(part) })),
    ];

    return (
        <ol className="flex flex-wrap gap-3 text-sm">
            {steps.map((step) => (
                <li
                    key={step.label}
                    className={`rounded-full px-3 py-1 ${step.done ? 'bg-emerald-100 text-emerald-800' : 'bg-stone-100 text-stone-500'}`}
                >
                    {step.done ? '✓' : '…'} {step.label}
                </li>
            ))}
        </ol>
    );
}

function MissingContent({ campaignId, part, editable }: { campaignId: number; part: Part; editable: boolean }) {
    return (
        <section className="flex items-center justify-between gap-3 rounded-lg border border-dashed border-stone-300 bg-white p-6 text-sm">
            <span>{partLabels[part]} içeriği yok.</span>
            {editable && (
                <button
                    type="button"
                    onClick={() =>
                        router.post(`/campaigns/${campaignId}/regenerations`, { part }, { preserveScroll: true })
                    }
                    className="rounded-md bg-stone-900 px-3 py-1.5 text-white hover:bg-stone-700"
                >
                    Claude ile üret
                </button>
            )}
        </section>
    );
}

function AiCalls({ calls }: { calls: Call[] }) {
    if (calls.length === 0) {
        return null;
    }
    const total = calls.reduce((sum, call) => sum + Number(call.cost_usd), 0);

    return (
        <details className="rounded-lg border border-stone-200 bg-white p-6">
            <summary className="cursor-pointer font-medium">
                AI çağrıları · {calls.length} çağrı · ${total.toFixed(4)}
            </summary>
            <table className="mt-4 w-full text-left text-sm">
                <thead className="text-stone-500">
                    <tr>
                        <th className="py-1 font-normal">Prompt</th>
                        <th className="py-1 font-normal">Model</th>
                        <th className="py-1 font-normal">Deneme</th>
                        <th className="py-1 font-normal">Durum</th>
                        <th className="py-1 font-normal">USD</th>
                        <th className="py-1 font-normal">Süre</th>
                    </tr>
                </thead>
                <tbody className="divide-y divide-stone-100">
                    {calls.map((call) => (
                        <tr key={call.id}>
                            <td className="py-1">{call.prompt_version}</td>
                            <td className="py-1">{call.model}</td>
                            <td className="py-1">{call.attempt}</td>
                            <td className="py-1">{call.status}</td>
                            <td className="py-1 tabular-nums">{call.cost_usd}</td>
                            <td className="py-1 tabular-nums">
                                {call.latency_ms === null ? '–' : `${(call.latency_ms / 1000).toFixed(1)} sn`}
                            </td>
                        </tr>
                    ))}
                </tbody>
            </table>
        </details>
    );
}
