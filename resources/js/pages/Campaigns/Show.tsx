import { router, useForm, usePoll } from '@inertiajs/react';
import { CircleAlert, Cpu, FileText, RotateCcw, Sparkles } from 'lucide-react';
import { useEffect, useRef, useState } from 'react';

import { useAppAbility } from '../../abilities';
import ApprovalSteps, { type Step } from '../../components/campaign/ApprovalSteps';
import { EmailCard, SmsCard } from '../../components/campaign/ContentCards';
import DeliveryPanel from '../../components/campaign/DeliveryPanel';
import InsightCard from '../../components/campaign/InsightCard';
import { partAnchor } from '../../components/campaign/PartCard';
import PlanCard from '../../components/campaign/PlanCard';
import ResultsPanel from '../../components/campaign/ResultsPanel';
import SchedulePanel from '../../components/campaign/SchedulePanel';
import SegmentCard from '../../components/campaign/SegmentCard';
import { StageBadge } from '../../components/campaign/StatusBadges';
import Timeline, { type ActivityLine } from '../../components/campaign/Timeline';
import {
    partLabels,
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
import Button from '../../components/ui/Button';
import Card from '../../components/ui/Card';
import Disclosure from '../../components/ui/Disclosure';
import Field, { FormAlert, inputClass } from '../../components/ui/Field';
import { SkeletonCard } from '../../components/ui/Skeleton';
import Table, { td, tdNum, th, thNum } from '../../components/ui/Table';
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

const workingLabels: Partial<Record<Campaign['stage'], string>> = {
    sending: 'Gönderiliyor…',
    summarizing: 'Claude özetliyor…',
};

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
    const [retrying, setRetrying] = useState(false);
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

    function retry() {
        router.post(
            `/campaigns/${campaign.id}/retry`,
            {},
            { preserveScroll: true, onStart: () => setRetrying(true), onFinish: () => setRetrying(false) },
        );
    }

    const ability = useAppAbility();
    const generating = campaign.stage === 'generating';
    const editable = campaign.status === 'draft' && !generating && campaign.stage !== 'clarifying';
    const contentByPart = new Map(contents.map((c) => [c.part, c]));
    const steps = approvalSteps(campaign, plan, segment, parts ?? [], contentByPart);

    return (
        <AppLayout
            title={campaign.name}
            titleExtra={<StageBadge stage={campaign.stage} />}
            description={
                <p aria-live="polite" className="flex items-center gap-2">
                    {polling && (
                        <>
                            <Sparkles aria-hidden className="size-4 text-ai motion-safe:animate-pulse" />
                            <span className="text-ai-ink">{workingLabels[campaign.stage] ?? 'Claude yazıyor…'}</span>
                        </>
                    )}
                </p>
            }
        >
            <Disclosure summary="Brief" icon={FileText}>
                <p className="max-w-prose rounded-md border border-line bg-surface p-4 leading-relaxed whitespace-pre-line text-ink">
                    {campaign.brief}
                </p>
            </Disclosure>

            {campaign.last_error && (
                <div
                    role="alert"
                    className="flex flex-wrap items-start justify-between gap-3 rounded-lg border border-danger/30 bg-danger-soft p-4 text-sm text-danger-ink"
                >
                    <p className="flex items-start gap-2">
                        <CircleAlert aria-hidden className="mt-0.5 size-4 shrink-0" />
                        <span className="whitespace-pre-line">{campaign.last_error}</span>
                    </p>
                    {campaign.can_retry && ability.can('send', 'Campaign') && (
                        <Button variant="danger" size="sm" icon={RotateCcw} loading={retrying} onClick={retry}>
                            Tekrar dene
                        </Button>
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

            {questions && ability.can('create', 'Campaign') && (
                <Clarify campaignId={campaign.id} questions={questions.questions} />
            )}

            {!delivery && !results && steps.length > 0 && <ApprovalSteps steps={steps} />}

            {plan ? (
                <PlanCard key={`plan-${campaign.plan_version}`} campaign={campaign} plan={plan} editable={editable} />
            ) : (
                generating && <SkeletonCard label="Plan" />
            )}
            {segment ? (
                <SegmentCard key={segment.definition} campaign={campaign} segment={segment} editable={editable} />
            ) : (
                generating && plan && <SkeletonCard label="Segment" />
            )}

            <div className="grid gap-6 xl:grid-cols-2">
                {(parts ?? []).map((part) => {
                    const content = contentByPart.get(part);
                    if (!content) {
                        return generating ? (
                            <SkeletonCard key={part} label={partLabels[part]} />
                        ) : (
                            <MissingContent
                                key={part}
                                campaignId={campaign.id}
                                part={part}
                                editable={editable && ability.can('edit', 'Campaign')}
                            />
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

function approvalSteps(
    campaign: Campaign,
    plan: Plan | null,
    segment: SegmentView | null,
    parts: Part[],
    contents: Map<Part, Content>,
): Step[] {
    if (!plan) {
        return [];
    }
    const generating = campaign.stage === 'generating';

    return [
        { part: 'plan', approval: campaign.plan_approval },
        {
            part: 'segment',
            approval: segment ? campaign.segment_approval : null,
            stale: campaign.segment_stale,
            generating,
        },
        ...parts.map((part) => {
            const content = contents.get(part);
            return { part, approval: content?.approval ?? null, stale: content?.stale, generating };
        }),
    ];
}

function Clarify({ campaignId, questions }: { campaignId: number; questions: Question[] }) {
    const form = useForm({ answers: questions.map((q) => ({ question_id: q.id, question: q.question, answer: '' })) });
    const errors = form.errors as Record<string, string | undefined>;

    function submit(event: React.FormEvent) {
        event.preventDefault();
        form.post(`/campaigns/${campaignId}/answers`, { preserveScroll: true });
    }

    const general = Object.entries(errors)
        .filter(([key]) => !/^answers\.\d+\./.test(key))
        .map(([, message]) => message);

    return (
        <Card
            tone="ai"
            title={
                <span className="flex items-center gap-2 text-ai-ink">
                    <Sparkles aria-hidden className="size-4" />
                    Claude&apos;un soruları
                </span>
            }
            description="Planı yazmadan önce birkaç şeyi netleştirmek istiyor."
        >
            <form onSubmit={submit} className="flex flex-col gap-5">
                <FormAlert messages={general} />
                {questions.map((q, i) => (
                    <Field
                        key={q.id}
                        id={`answer-${q.id}`}
                        label={q.question}
                        hint={q.reason}
                        error={errors[`answers.${i}.answer`]}
                        required
                    >
                        <textarea
                            rows={2}
                            value={form.data.answers[i].answer}
                            onChange={(e) =>
                                form.setData(
                                    'answers',
                                    form.data.answers.map((a, j) => (j === i ? { ...a, answer: e.target.value } : a)),
                                )
                            }
                            className={inputClass}
                        />
                    </Field>
                ))}
                <div>
                    <Button type="submit" loading={form.processing}>
                        Cevapla
                    </Button>
                </div>
            </form>
        </Card>
    );
}

function MissingContent({ campaignId, part, editable }: { campaignId: number; part: Part; editable: boolean }) {
    const [sending, setSending] = useState(false);

    return (
        <section
            id={partAnchor(part)}
            className="flex scroll-mt-24 flex-wrap items-center justify-between gap-3 rounded-lg border border-dashed border-line-strong bg-surface p-6 text-sm"
        >
            <span className="text-ink-muted">{partLabels[part]} içeriği yok.</span>
            {editable && (
                <Button
                    size="sm"
                    icon={Sparkles}
                    loading={sending}
                    onClick={() =>
                        router.post(
                            `/campaigns/${campaignId}/regenerations`,
                            { part },
                            {
                                preserveScroll: true,
                                onStart: () => setSending(true),
                                onFinish: () => setSending(false),
                            },
                        )
                    }
                >
                    Claude ile üret
                </Button>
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
        <Disclosure card icon={Cpu} summary="AI çağrıları" meta={`· ${calls.length} çağrı · $${total.toFixed(4)}`}>
            <Table
                head={
                    <>
                        <th className={th}>Prompt</th>
                        <th className={th}>Model</th>
                        <th className={thNum}>Deneme</th>
                        <th className={th}>Durum</th>
                        <th className={thNum}>USD</th>
                        <th className={thNum}>Süre</th>
                    </>
                }
            >
                {calls.map((call) => (
                    <tr key={call.id}>
                        <td className={`${td} font-mono text-xs`}>{call.prompt_version}</td>
                        <td className={td}>{call.model}</td>
                        <td className={tdNum}>{call.attempt}</td>
                        <td className={td}>{call.status}</td>
                        <td className={tdNum}>{call.cost_usd}</td>
                        <td className={tdNum}>
                            {call.latency_ms === null ? '–' : `${(call.latency_ms / 1000).toFixed(1)} sn`}
                        </td>
                    </tr>
                ))}
            </Table>
        </Disclosure>
    );
}
