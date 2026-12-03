import {
    Ban,
    CalendarClock,
    CircleAlert,
    CircleCheck,
    CircleX,
    ClipboardCheck,
    Clock,
    LoaderCircle,
    MessageCircleQuestion,
    Send,
    Sparkles,
    TriangleAlert,
    type LucideIcon,
} from 'lucide-react';

import Badge, { type Tone } from '../ui/Badge';
import { stageLabels, type Approval, type Stage } from './types';

export const stageStyles: Record<Stage, { tone: Tone; icon: LucideIcon; busy?: boolean }> = {
    generating: { tone: 'ai', icon: Sparkles, busy: true },
    clarifying: { tone: 'ai', icon: MessageCircleQuestion },
    review: { tone: 'warning', icon: ClipboardCheck },
    scheduled: { tone: 'info', icon: CalendarClock },
    ready_to_send: { tone: 'info', icon: Send },
    sending: { tone: 'info', icon: LoaderCircle, busy: true },
    sent: { tone: 'success', icon: CircleCheck },
    summarizing: { tone: 'ai', icon: Sparkles, busy: true },
    failed: { tone: 'danger', icon: CircleAlert },
    cancelled: { tone: 'neutral', icon: Ban },
};

export function StageBadge({ stage }: { stage: Stage }) {
    const style = stageStyles[stage];
    return (
        <Badge tone={style.tone} icon={style.icon} pulse={style.busy}>
            {stageLabels[stage]}
        </Badge>
    );
}

export const approvalLabels: Record<Approval, string> = {
    pending: 'Onay bekliyor',
    approved: 'Onaylandı',
    rejected: 'Reddedildi',
};

export const approvalStyles: Record<Approval, { tone: Tone; icon: LucideIcon }> = {
    pending: { tone: 'warning', icon: Clock },
    approved: { tone: 'success', icon: CircleCheck },
    rejected: { tone: 'danger', icon: CircleX },
};

export function ApprovalBadge({ approval }: { approval: Approval }) {
    const style = approvalStyles[approval];
    return (
        <Badge tone={style.tone} icon={style.icon}>
            {approvalLabels[approval]}
        </Badge>
    );
}

export function StaleBadge() {
    return (
        <Badge tone="warning" icon={TriangleAlert}>
            Eski plana göre
        </Badge>
    );
}
