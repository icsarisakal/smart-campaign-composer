import { Link } from '@inertiajs/react';

import { channelLabels, type Channel } from '../../components/SegmentPreview';
import { stageLabels, type Stage } from '../../components/campaign/types';
import AppLayout from '../../layouts/AppLayout';

interface Summary {
    id: number;
    name: string;
    stage: Stage;
    channels: Channel[] | null;
    scheduled_at: string | null;
    created_at: string;
}

export default function Index({ campaigns }: { campaigns: Summary[] }) {
    return (
        <AppLayout title="Kampanyalar">
            <div>
                <Link
                    href="/campaigns/create"
                    className="rounded-md bg-stone-900 px-4 py-2 text-sm font-medium text-white hover:bg-stone-700"
                >
                    Yeni kampanya
                </Link>
            </div>

            {campaigns.length === 0 ? (
                <p className="text-sm text-stone-500">Henüz kampanya yok. Doğal dille bir brief yazarak başlayın.</p>
            ) : (
                <section className="divide-y divide-stone-100 rounded-lg border border-stone-200 bg-white">
                    {campaigns.map((c) => (
                        <Link
                            key={c.id}
                            href={`/campaigns/${c.id}`}
                            className="flex flex-wrap items-center justify-between gap-3 px-6 py-4 hover:bg-stone-50"
                        >
                            <div>
                                <p className="font-medium">{c.name}</p>
                                <p className="text-xs text-stone-500">
                                    {(c.channels ?? []).map((ch) => channelLabels[ch]).join(' + ') || 'Kanal henüz yok'}{' '}
                                    · {new Date(c.created_at).toLocaleString('tr-TR')}
                                </p>
                            </div>
                            <div className="flex items-center gap-3 text-sm">
                                {c.scheduled_at && (
                                    <span className="text-stone-500">
                                        {new Date(c.scheduled_at).toLocaleString('tr-TR', {
                                            timeZone: 'Europe/Istanbul',
                                        })}
                                    </span>
                                )}
                                <span className="rounded bg-stone-100 px-2 py-0.5">{stageLabels[c.stage]}</span>
                            </div>
                        </Link>
                    ))}
                </section>
            )}
        </AppLayout>
    );
}
