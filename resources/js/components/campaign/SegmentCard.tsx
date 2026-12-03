import { useForm } from '@inertiajs/react';
import { useState } from 'react';

import SegmentPreview from '../SegmentPreview';
import PartCard from './PartCard';
import type { Campaign, SegmentView } from './types';

export default function SegmentCard({
    campaign,
    segment,
    editable,
}: {
    campaign: Campaign;
    segment: SegmentView;
    editable: boolean;
}) {
    const [editing, setEditing] = useState(false);
    const form = useForm({ definition: segment.definition });

    function save(event: React.FormEvent) {
        event.preventDefault();
        form.put(`/campaigns/${campaign.id}/segment`, { preserveScroll: true, onSuccess: () => setEditing(false) });
    }

    return (
        <PartCard
            campaignId={campaign.id}
            part="segment"
            title="Segment"
            approval={campaign.segment_approval}
            stale={campaign.segment_stale}
            editable={editable}
            onEdit={() => setEditing(!editing)}
        >
            {editing ? (
                <form onSubmit={save} className="flex flex-col gap-3">
                    <textarea
                        value={form.data.definition}
                        onChange={(e) => form.setData('definition', e.target.value)}
                        rows={16}
                        spellCheck={false}
                        className="w-full rounded-md border border-stone-300 px-3 py-2 font-mono text-xs"
                    />
                    {form.errors.definition && (
                        <p className="text-sm whitespace-pre-line text-red-600">{form.errors.definition}</p>
                    )}
                    <div>
                        <button
                            type="submit"
                            disabled={form.processing}
                            className="rounded-md bg-stone-900 px-4 py-2 text-sm text-white hover:bg-stone-700"
                        >
                            Kaydet ve önizle
                        </button>
                    </div>
                </form>
            ) : (
                <>
                    {segment.preview ? (
                        <SegmentPreview preview={segment.preview} />
                    ) : (
                        <p className="text-sm text-stone-500">Önizleme yok.</p>
                    )}
                    <details className="text-sm">
                        <summary className="cursor-pointer text-stone-500">Tanım (JSON)</summary>
                        <pre className="mt-2 overflow-x-auto rounded bg-stone-50 p-3 text-xs">{segment.definition}</pre>
                    </details>
                </>
            )}
        </PartCard>
    );
}
