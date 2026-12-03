import { CircleCheck, CircleDashed, CircleX, Clock, LoaderCircle, TriangleAlert, type LucideIcon } from 'lucide-react';

import { cardClass } from '../ui/Card';
import { partAnchor } from './PartCard';
import { partLabels, type Approval, type Part } from './types';

export interface Step {
    part: Part;
    approval: Approval | null;
    stale?: boolean;
    generating?: boolean;
}

type State = 'approved' | 'rejected' | 'pending' | 'stale' | 'waiting' | 'missing';

const states: Record<State, { icon: LucideIcon; label: string; className: string; spin?: boolean }> = {
    approved: { icon: CircleCheck, label: 'Onaylandı', className: 'text-success' },
    rejected: { icon: CircleX, label: 'Reddedildi', className: 'text-danger' },
    pending: { icon: Clock, label: 'Onay bekliyor', className: 'text-warning' },
    stale: { icon: TriangleAlert, label: 'Eski plana göre', className: 'text-warning' },
    waiting: { icon: LoaderCircle, label: 'Claude yazıyor', className: 'text-ai', spin: true },
    missing: { icon: CircleDashed, label: 'Henüz yok', className: 'text-ink-subtle' },
};

function stateOf(step: Step): State {
    if (step.approval === null) {
        return step.generating ? 'waiting' : 'missing';
    }
    if (step.stale && step.approval !== 'approved') {
        return 'stale';
    }
    return step.approval;
}

// ApprovalSteps shows at a glance which parts are approved, each a link to its card.
export default function ApprovalSteps({ steps }: { steps: Step[] }) {
    const approved = steps.filter((s) => s.approval === 'approved').length;

    return (
        <nav aria-label="Onay durumu" className={`${cardClass} flex flex-col gap-3 p-4 sm:flex-row sm:items-center`}>
            <p className="shrink-0 text-sm font-medium tabular-nums">
                {approved} / {steps.length} onaylandı
            </p>
            <ol className="flex flex-1 flex-wrap gap-2">
                {steps.map((step) => {
                    const state = states[stateOf(step)];
                    const Icon = state.icon;
                    return (
                        <li key={step.part}>
                            <a
                                href={`#${partAnchor(step.part)}`}
                                className="flex items-center gap-2 rounded-md border border-line px-3 py-1.5 text-sm transition-colors duration-150 hover:bg-subtle"
                            >
                                <Icon
                                    aria-hidden
                                    className={`size-4 ${state.className} ${state.spin ? 'motion-safe:animate-spin' : ''}`}
                                />
                                <span className="font-medium">{partLabels[step.part]}</span>
                                <span className="text-ink-subtle">{state.label}</span>
                            </a>
                        </li>
                    );
                })}
            </ol>
        </nav>
    );
}
