import { useForm } from '@inertiajs/react';
import { BookOpen, Eye, Sparkles } from 'lucide-react';
import { useState } from 'react';

import SegmentPreview, { channelLabels, type Channel, type Preview } from '../../components/SegmentPreview';
import Button from '../../components/ui/Button';
import Card from '../../components/ui/Card';
import Disclosure from '../../components/ui/Disclosure';
import Field, { FieldError, inputClass, monoInputClass } from '../../components/ui/Field';
import AppLayout from '../../layouts/AppLayout';

interface CatalogField {
    field: string;
    label: string;
    type: 'number' | 'enum' | 'boolean';
    operators: string[];
    enum_values?: string[];
    description?: string;
}

interface Catalog {
    fields: CatalogField[];
    events: { event_type: string; label: string; filters: CatalogField[] }[];
}

interface Props {
    catalog: Catalog;
    example: string;
    model: string;
}

export default function Lab({ catalog, example, model }: Props) {
    const [preview, setPreview] = useState<Preview | null>(null);

    const draft = useForm<{ description: string; channels: Channel[] }>({ description: '', channels: ['sms'] });
    const definition = useForm({ definition: example });

    function takeDefinition(flash: Record<string, unknown>) {
        if (typeof flash.definition === 'string') {
            definition.setData('definition', flash.definition);
        }
    }

    function generate(event: React.FormEvent) {
        event.preventDefault();
        draft.post('/segments/lab/drafts', {
            preserveState: true,
            preserveScroll: true,
            onFlash: (flash) => {
                takeDefinition(flash);
                setPreview(null);
            },
        });
    }

    function runPreview(event: React.FormEvent) {
        event.preventDefault();
        definition.post('/segments/lab/previews', {
            preserveState: true,
            preserveScroll: true,
            onFlash: (flash) => {
                takeDefinition(flash);
                setPreview((flash.preview as Preview | undefined) ?? null);
            },
        });
    }

    function toggleChannel(channel: Channel) {
        const channels = draft.data.channels.includes(channel)
            ? draft.data.channels.filter((c) => c !== channel)
            : [...draft.data.channels, channel];
        draft.setData('channels', channels);
    }

    return (
        <AppLayout
            title="Segment Lab"
            description={
                <>
                    Kitleyi doğal dille tarif edin; Claude ({model}) bir segment tanımı yazsın. Tanımı JSON olarak
                    düzenleyip kimlere ulaşacağını önizleyin. AI SQL yazmaz: tanım izinli alan kataloğuna göre
                    doğrulanır ve parametreli sorguya çevrilir.
                </>
            }
        >
            <div className="grid gap-6 lg:grid-cols-2">
                <Card
                    title={
                        <span className="flex items-center gap-2">
                            <span className="flex size-6 items-center justify-center rounded-full bg-primary-soft text-xs font-semibold text-primary-ink">
                                1
                            </span>
                            Kitle tarifi
                        </span>
                    }
                >
                    <form onSubmit={generate} className="flex flex-col gap-4">
                        <Field id="lab-description" label="Tarif" error={draft.errors.description} required>
                            <textarea
                                value={draft.data.description}
                                onChange={(e) => draft.setData('description', e.target.value)}
                                rows={6}
                                placeholder="Örn. İstanbul'da yaşayan, son 60 günde en az 3 kez kozmetik ürünü görüntülemiş ama son 30 günde sipariş vermemiş kadınlar"
                                className={`${inputClass} leading-relaxed`}
                            />
                        </Field>
                        <fieldset className="flex flex-col gap-1.5">
                            <legend className="mb-1.5 text-sm font-medium">Kanallar</legend>
                            <div className="flex items-center gap-5 text-sm">
                                {(['sms', 'email'] as Channel[]).map((channel) => (
                                    <label key={channel} className="flex items-center gap-2">
                                        <input
                                            type="checkbox"
                                            checked={draft.data.channels.includes(channel)}
                                            onChange={() => toggleChannel(channel)}
                                            className="size-4"
                                        />
                                        {channelLabels[channel]}
                                    </label>
                                ))}
                            </div>
                            <FieldError message={draft.errors.channels} />
                        </fieldset>
                        <div>
                            <Button type="submit" icon={Sparkles} loading={draft.processing}>
                                {draft.processing ? 'Claude yazıyor…' : 'AI ile oluştur'}
                            </Button>
                        </div>
                    </form>
                </Card>

                <Card
                    title={
                        <span className="flex items-center gap-2">
                            <span className="flex size-6 items-center justify-center rounded-full bg-primary-soft text-xs font-semibold text-primary-ink">
                                2
                            </span>
                            Segment tanımı
                        </span>
                    }
                >
                    <form onSubmit={runPreview} className="flex flex-col gap-4">
                        <Field id="lab-definition" label="Tanım (JSON)" error={definition.errors.definition}>
                            <textarea
                                value={definition.data.definition}
                                onChange={(e) => definition.setData('definition', e.target.value)}
                                rows={16}
                                spellCheck={false}
                                className={monoInputClass}
                            />
                        </Field>
                        <div>
                            <Button type="submit" variant="secondary" icon={Eye} loading={definition.processing}>
                                {definition.processing ? 'Hesaplanıyor…' : 'Önizle'}
                            </Button>
                        </div>
                    </form>
                </Card>
            </div>

            {preview && <SegmentPreview preview={preview} />}

            <CatalogReference catalog={catalog} />
        </AppLayout>
    );
}

function CatalogReference({ catalog }: { catalog: Catalog }) {
    return (
        <Disclosure card icon={BookOpen} summary="Alan kataloğu">
            <div className="grid gap-6 lg:grid-cols-2">
                <div>
                    <h3 className="text-sm font-semibold">Müşteri alanları</h3>
                    <ul className="mt-2 flex flex-col divide-y divide-line text-sm">
                        {catalog.fields.map((f) => (
                            <li key={f.field} className="py-2">
                                <code className="rounded bg-subtle px-1.5 py-0.5 font-mono text-xs">{f.field}</code>{' '}
                                {f.label}
                                <span className="text-ink-subtle"> · {f.operators.join(', ')}</span>
                                {f.enum_values && (
                                    <span className="mt-1 block text-xs text-ink-subtle">
                                        {f.enum_values.join(', ')}
                                    </span>
                                )}
                            </li>
                        ))}
                    </ul>
                </div>
                <div>
                    <h3 className="text-sm font-semibold">Olaylar</h3>
                    <ul className="mt-2 flex flex-col divide-y divide-line text-sm">
                        {catalog.events.map((e) => (
                            <li key={e.event_type} className="py-2">
                                <code className="rounded bg-subtle px-1.5 py-0.5 font-mono text-xs">
                                    {e.event_type}
                                </code>{' '}
                                {e.label}
                                <span className="mt-1 block text-xs text-ink-subtle">
                                    Filtreler: {e.filters.map((f) => f.field).join(', ')}
                                </span>
                            </li>
                        ))}
                    </ul>
                </div>
            </div>
        </Disclosure>
    );
}
