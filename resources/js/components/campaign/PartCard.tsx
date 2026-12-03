import { router } from '@inertiajs/react';
import { Check, Pencil, RefreshCw, Sparkles, ThumbsDown } from 'lucide-react';
import { useState, type ReactNode } from 'react';

import { useAppAbility } from '../../abilities';
import Button from '../ui/Button';
import Card from '../ui/Card';
import ConfirmDialog from '../ui/ConfirmDialog';
import { inputClass } from '../ui/Field';
import { ApprovalBadge, StaleBadge } from './StatusBadges';
import type { Approval, Part } from './types';

interface Props {
    campaignId: number;
    part: Part;
    title: string;
    approval: Approval;
    stale?: boolean;
    version?: number;
    editable: boolean;
    editing?: boolean;
    onEdit?: () => void;
    children: ReactNode;
}

type Pending = 'approved' | 'rejected' | 'regenerate' | null;

export const partAnchor = (part: Part) => `part-${part.replace('.', '-')}`;

// PartCard frames one approvable part with its approval state and the actions every
// part shares: approve, reject, and regenerate with feedback. While one of them is on
// its way, every action of the card waits.
export default function PartCard({
    campaignId,
    part,
    title,
    approval,
    stale,
    version,
    editable,
    editing,
    onEdit,
    children,
}: Props) {
    const [feedback, setFeedback] = useState('');
    const [asking, setAsking] = useState(false);
    const [confirmReject, setConfirmReject] = useState(false);
    const [pending, setPending] = useState<Pending>(null);
    const busy = pending !== null;
    const ability = useAppAbility();
    const canEdit = ability.can('edit', 'Campaign');
    const canApprove = ability.can('approve', 'Campaign');

    function decide(decision: Exclude<Approval, 'pending'>) {
        router.post(
            `/campaigns/${campaignId}/approvals`,
            { part, decision },
            {
                preserveScroll: true,
                onStart: () => setPending(decision),
                onFinish: () => {
                    setPending(null);
                    setConfirmReject(false);
                },
            },
        );
    }

    function regenerate() {
        router.post(
            `/campaigns/${campaignId}/regenerations`,
            { part, feedback },
            {
                preserveScroll: true,
                onStart: () => setPending('regenerate'),
                onFinish: () => setPending(null),
                onSuccess: () => {
                    setFeedback('');
                    setAsking(false);
                },
            },
        );
    }

    const feedbackId = `${partAnchor(part)}-feedback`;

    return (
        <Card
            id={partAnchor(part)}
            title={title}
            titleExtra={
                <>
                    {version !== undefined && <span className="text-xs text-ink-subtle tabular-nums">v{version}</span>}
                    <ApprovalBadge approval={approval} />
                    {stale && <StaleBadge />}
                </>
            }
            actions={
                editable && (
                    <>
                        {onEdit && canEdit && (
                            <Button variant="ghost" size="sm" icon={Pencil} onClick={onEdit} disabled={busy}>
                                {editing ? 'Düzenlemeyi kapat' : 'Düzenle'}
                            </Button>
                        )}
                        {canEdit && (
                            <Button
                                variant="ghost"
                                size="sm"
                                icon={RefreshCw}
                                onClick={() => setAsking(!asking)}
                                aria-expanded={asking}
                                aria-controls={feedbackId}
                                disabled={busy}
                            >
                                Yeniden üret
                            </Button>
                        )}
                        {canApprove && approval !== 'rejected' && (
                            <Button
                                variant="secondary"
                                size="sm"
                                icon={ThumbsDown}
                                onClick={() => setConfirmReject(true)}
                                disabled={busy}
                            >
                                Reddet
                            </Button>
                        )}
                        {canApprove && approval !== 'approved' && !stale && (
                            <Button
                                variant="success"
                                size="sm"
                                icon={Check}
                                onClick={() => decide('approved')}
                                loading={pending === 'approved'}
                                disabled={busy}
                            >
                                Onayla
                            </Button>
                        )}
                    </>
                )
            }
        >
            {asking && (
                <div id={feedbackId} className="flex flex-col gap-2 rounded-md border border-ai/20 bg-ai-soft p-3">
                    <label htmlFor={`${feedbackId}-text`} className="text-sm font-medium text-ai-ink">
                        Claude&apos;a not
                    </label>
                    <textarea
                        id={`${feedbackId}-text`}
                        value={feedback}
                        onChange={(e) => setFeedback(e.target.value)}
                        rows={2}
                        placeholder="Ne değişsin? Boş bırakırsanız Claude yeniden yazar."
                        className={inputClass}
                    />
                    <div className="flex gap-2">
                        <Button
                            size="sm"
                            icon={Sparkles}
                            onClick={regenerate}
                            loading={pending === 'regenerate'}
                            disabled={busy}
                        >
                            Claude ile yeniden üret
                        </Button>
                        <Button size="sm" variant="ghost" onClick={() => setAsking(false)} disabled={busy}>
                            Vazgeç
                        </Button>
                    </div>
                </div>
            )}

            {children}

            <ConfirmDialog
                open={confirmReject}
                title={`${title} reddedilsin mi?`}
                confirmLabel="Reddet"
                loading={pending === 'rejected'}
                onConfirm={() => decide('rejected')}
                onCancel={() => setConfirmReject(false)}
            >
                Reddedilen parça onaylanana kadar kampanya planlanamaz. Sonra düzenleyebilir ya da Claude&apos;a yeniden
                ürettirebilirsiniz.
            </ConfirmDialog>
        </Card>
    );
}
