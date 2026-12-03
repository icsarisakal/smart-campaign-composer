import { router } from '@inertiajs/react';
import { useState, type ReactNode } from 'react';

import type { Approval, Part } from './types';

const approvalStyles: Record<Approval, string> = {
    pending: 'bg-stone-100 text-stone-700',
    approved: 'bg-emerald-100 text-emerald-800',
    rejected: 'bg-red-100 text-red-800',
};

const approvalLabels: Record<Approval, string> = { pending: 'Bekliyor', approved: 'Onaylandı', rejected: 'Reddedildi' };

interface Props {
    campaignId: number;
    part: Part;
    title: string;
    approval: Approval;
    stale?: boolean;
    version?: number;
    editable: boolean;
    onEdit?: () => void;
    children: ReactNode;
}

// PartCard frames one approvable part with its approval state and the actions every
// part shares: approve, reject, and regenerate with feedback.
export default function PartCard({
    campaignId,
    part,
    title,
    approval,
    stale,
    version,
    editable,
    onEdit,
    children,
}: Props) {
    const [feedback, setFeedback] = useState('');
    const [asking, setAsking] = useState(false);

    function decide(decision: Approval) {
        router.post(`/campaigns/${campaignId}/approvals`, { part, decision }, { preserveScroll: true });
    }

    function regenerate() {
        router.post(
            `/campaigns/${campaignId}/regenerations`,
            { part, feedback },
            {
                preserveScroll: true,
                onSuccess: () => {
                    setFeedback('');
                    setAsking(false);
                },
            },
        );
    }

    return (
        <section className="flex flex-col gap-4 rounded-lg border border-stone-200 bg-white p-6">
            <header className="flex flex-wrap items-center justify-between gap-2">
                <div className="flex items-center gap-2">
                    <h2 className="font-medium">{title}</h2>
                    {version !== undefined && <span className="text-xs text-stone-400">v{version}</span>}
                    <span className={`rounded px-2 py-0.5 text-xs ${approvalStyles[approval]}`}>
                        {approvalLabels[approval]}
                    </span>
                    {stale && (
                        <span className="rounded bg-amber-100 px-2 py-0.5 text-xs text-amber-800">Eski plana göre</span>
                    )}
                </div>
                {editable && (
                    <div className="flex flex-wrap gap-2 text-sm">
                        {onEdit && (
                            <button
                                type="button"
                                onClick={onEdit}
                                className="rounded-md border border-stone-300 px-3 py-1 hover:bg-stone-50"
                            >
                                Düzenle
                            </button>
                        )}
                        <button
                            type="button"
                            onClick={() => setAsking(!asking)}
                            className="rounded-md border border-stone-300 px-3 py-1 hover:bg-stone-50"
                        >
                            Yeniden üret
                        </button>
                        {approval !== 'rejected' && (
                            <button
                                type="button"
                                onClick={() => decide('rejected')}
                                className="rounded-md border border-stone-300 px-3 py-1 hover:bg-stone-50"
                            >
                                Reddet
                            </button>
                        )}
                        {approval !== 'approved' && !stale && (
                            <button
                                type="button"
                                onClick={() => decide('approved')}
                                className="rounded-md bg-emerald-700 px-3 py-1 text-white hover:bg-emerald-600"
                            >
                                Onayla
                            </button>
                        )}
                    </div>
                )}
            </header>

            {asking && (
                <div className="flex flex-col gap-2 rounded-md bg-stone-50 p-3">
                    <textarea
                        value={feedback}
                        onChange={(e) => setFeedback(e.target.value)}
                        rows={2}
                        placeholder="Ne değişsin? (boş bırakırsanız Claude yeniden yazar)"
                        className="w-full rounded-md border border-stone-300 px-3 py-2 text-sm"
                    />
                    <div>
                        <button
                            type="button"
                            onClick={regenerate}
                            className="rounded-md bg-stone-900 px-3 py-1.5 text-sm text-white hover:bg-stone-700"
                        >
                            Claude ile yeniden üret
                        </button>
                    </div>
                </div>
            )}

            {children}
        </section>
    );
}
