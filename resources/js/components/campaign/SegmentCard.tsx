import { useForm } from '@inertiajs/react';
import { useState } from 'react';

import { PreviewStats } from '../SegmentPreview';
import Button from '../ui/Button';
import Disclosure from '../ui/Disclosure';
import Field, { monoInputClass } from '../ui/Field';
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
            editing={editing}
            onEdit={() => setEditing(!editing)}
        >
            {editing ? (
                <form onSubmit={save} className="flex flex-col gap-4">
                    <Field id="segment-definition" label="Tanım (JSON)" error={form.errors.definition}>
                        <textarea
                            value={form.data.definition}
                            onChange={(e) => form.setData('definition', e.target.value)}
                            rows={16}
                            spellCheck={false}
                            className={monoInputClass}
                        />
                    </Field>
                    <div className="flex gap-2">
                        <Button type="submit" loading={form.processing}>
                            Kaydet ve önizle
                        </Button>
                        <Button variant="ghost" onClick={() => setEditing(false)} disabled={form.processing}>
                            Vazgeç
                        </Button>
                    </div>
                </form>
            ) : (
                <>
                    {segment.preview ? (
                        <PreviewStats preview={segment.preview} />
                    ) : (
                        <p className="text-sm text-ink-muted">Önizleme yok.</p>
                    )}
                    <Disclosure summary="Tanım (JSON)">
                        <pre className="overflow-x-auto rounded-md border border-line bg-subtle p-3 font-mono text-xs leading-relaxed">
                            {segment.definition}
                        </pre>
                    </Disclosure>
                </>
            )}
        </PartCard>
    );
}
