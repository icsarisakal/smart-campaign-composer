import { Link } from '@inertiajs/react';
import { Bot, Cog, History, User, type LucideIcon } from 'lucide-react';

import { formatDateTime } from '../charts/format';
import Badge, { type Tone } from '../ui/Badge';
import Disclosure from '../ui/Disclosure';

export type Actor = 'user' | 'system' | 'ai';

export interface ActivityLine {
    id: number;
    type: string;
    message: string;
    actor: Actor;
    created_at: string;
}

export const actorLabels: Record<Actor, string> = { user: 'Siz', system: 'Sistem', ai: 'Claude' };

const actorStyles: Record<Actor, { tone: Tone; icon: LucideIcon }> = {
    user: { tone: 'primary', icon: User },
    system: { tone: 'neutral', icon: Cog },
    ai: { tone: 'ai', icon: Bot },
};

export function ActorBadge({ actor }: { actor: Actor }) {
    return (
        <Badge tone={actorStyles[actor].tone} icon={actorStyles[actor].icon}>
            {actorLabels[actor]}
        </Badge>
    );
}

// Timeline lists what happened to a campaign, newest first. Lines are written a
// moment after they happen, so the latest may appear on the next refresh.
export default function Timeline({ campaignId, lines }: { campaignId: number; lines: ActivityLine[] }) {
    if (lines.length === 0) {
        return null;
    }

    return (
        <Disclosure card summary="Geçmiş" meta={`· ${lines.length} kayıt`} icon={History}>
            <ol className="flex flex-col gap-3 text-sm">
                {lines.map((line) => (
                    <li key={line.id} className="flex flex-wrap items-baseline gap-x-3 gap-y-1">
                        <time dateTime={line.created_at} className="w-36 shrink-0 text-xs text-ink-subtle tabular-nums">
                            {formatDateTime(line.created_at, 'seconds')}
                        </time>
                        <ActorBadge actor={line.actor} />
                        <span className="min-w-0 flex-1">{line.message}</span>
                    </li>
                ))}
            </ol>
            <Link
                href={`/audit?entity=campaign&entity_id=${campaignId}`}
                className="mt-4 inline-block text-sm font-medium text-primary-ink underline-offset-2 hover:underline"
            >
                Denetim kayıtlarını gör
            </Link>
        </Disclosure>
    );
}
