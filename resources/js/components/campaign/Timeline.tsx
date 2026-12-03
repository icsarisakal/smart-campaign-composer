export type Actor = 'user' | 'system' | 'ai';

export interface ActivityLine {
    id: number;
    type: string;
    message: string;
    actor: Actor;
    created_at: string;
}

export const actorLabels: Record<Actor, string> = { user: 'Siz', system: 'Sistem', ai: 'Claude' };

const actorStyles: Record<Actor, string> = {
    user: 'bg-stone-900 text-white',
    system: 'bg-stone-200 text-stone-700',
    ai: 'bg-amber-100 text-amber-900',
};

export function ActorBadge({ actor }: { actor: Actor }) {
    return <span className={`rounded px-1.5 py-0.5 text-xs ${actorStyles[actor]}`}>{actorLabels[actor]}</span>;
}

// Timeline lists what happened to a campaign, newest first. Lines are written a
// moment after they happen, so the latest may appear on the next refresh.
export default function Timeline({ campaignId, lines }: { campaignId: number; lines: ActivityLine[] }) {
    if (lines.length === 0) {
        return null;
    }

    return (
        <details className="rounded-lg border border-stone-200 bg-white p-6">
            <summary className="cursor-pointer font-medium">Geçmiş · {lines.length} kayıt</summary>
            <ol className="mt-4 flex flex-col gap-2 text-sm">
                {lines.map((line) => (
                    <li key={line.id} className="flex flex-wrap items-baseline gap-2">
                        <time className="w-32 shrink-0 text-xs text-stone-500 tabular-nums">
                            {new Date(line.created_at).toLocaleString('tr-TR', {
                                timeZone: 'Europe/Istanbul',
                                dateStyle: 'short',
                                timeStyle: 'medium',
                            })}
                        </time>
                        <ActorBadge actor={line.actor} />
                        <span>{line.message}</span>
                    </li>
                ))}
            </ol>
            <a
                href={`/audit?entity=campaign&entity_id=${campaignId}`}
                className="mt-4 inline-block text-sm text-stone-600 underline-offset-2 hover:underline"
            >
                Denetim kayıtlarını gör
            </a>
        </details>
    );
}
