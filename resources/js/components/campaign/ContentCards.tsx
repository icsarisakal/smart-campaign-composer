import { useForm } from '@inertiajs/react';
import { useState } from 'react';

import Button from '../ui/Button';
import Field, { FormAlert, inputClass } from '../ui/Field';
import PartCard from './PartCard';
import { partLabels, type Content } from './types';

function FormActions({ processing, onCancel }: { processing: boolean; onCancel: () => void }) {
    return (
        <div className="flex gap-2">
            <Button type="submit" loading={processing}>
                Kaydet
            </Button>
            <Button variant="ghost" onClick={onCancel} disabled={processing}>
                Vazgeç
            </Button>
        </div>
    );
}

export function SmsCard({
    campaignId,
    content,
    editable,
}: {
    campaignId: number;
    content: Content;
    editable: boolean;
}) {
    const [editing, setEditing] = useState(false);
    const form = useForm({ body_text: content.sms?.body_text ?? '' });
    const errors = form.errors as Record<string, string | undefined>;
    const sms = content.sms;

    function save(event: React.FormEvent) {
        event.preventDefault();
        form.put(`/campaigns/${campaignId}/contents/${content.id}`, {
            preserveScroll: true,
            onSuccess: () => setEditing(false),
        });
    }

    return (
        <PartCard
            campaignId={campaignId}
            part={content.part}
            title={partLabels[content.part]}
            approval={content.approval}
            stale={content.stale}
            version={content.version}
            editable={editable}
            editing={editing}
            onEdit={() => setEditing(!editing)}
        >
            {editing ? (
                <form onSubmit={save} className="flex flex-col gap-4">
                    <FormAlert messages={[errors.content]} />
                    <Field
                        id={`sms-${content.id}-body`}
                        label="Mesaj"
                        error={errors.body_text}
                        hint={
                            <>
                                Ret metni otomatik eklenir. Yalnızca {'{{ad}}'} yer tutucusu kullanılabilir. ş, ğ, ı, İ,
                                ç mesajı 70 karakterlik UCS-2&apos;ye düşürür.
                            </>
                        }
                    >
                        <textarea
                            value={form.data.body_text}
                            onChange={(e) => form.setData('body_text', e.target.value)}
                            rows={4}
                            className={inputClass}
                        />
                    </Field>
                    <FormActions processing={form.processing} onCancel={() => setEditing(false)} />
                </form>
            ) : (
                sms && (
                    <div className="flex flex-col gap-2">
                        <p className="rounded-lg rounded-tl-sm border border-line bg-subtle p-4 text-sm leading-relaxed whitespace-pre-line">
                            {sms.message}
                        </p>
                        <p
                            className={`text-xs tabular-nums ${sms.info.parts > 2 ? 'font-medium text-danger-ink' : 'text-ink-subtle'}`}
                        >
                            En kötü durumda {sms.info.characters} karakter ·{' '}
                            {sms.info.encoding === 'ucs2' ? 'UCS-2' : 'GSM-7'} · {sms.info.parts} parça
                            {sms.info.non_gsm &&
                                sms.info.non_gsm.length > 0 &&
                                ` (UCS-2 nedeni: ${sms.info.non_gsm.join(' ')})`}
                        </p>
                    </div>
                )
            )}
        </PartCard>
    );
}

export function EmailCard({
    campaignId,
    content,
    editable,
}: {
    campaignId: number;
    content: Content;
    editable: boolean;
}) {
    const [editing, setEditing] = useState(false);
    const blocks = content.email;
    const form = useForm({
        subject: blocks?.subject ?? '',
        preheader: blocks?.preheader ?? '',
        headline: blocks?.headline ?? '',
        paragraphs: (blocks?.paragraphs ?? []).join('\n\n'),
        cta_label: blocks?.cta.label ?? '',
        cta_url: blocks?.cta.url ?? '',
    });
    const errors = form.errors as Record<string, string | undefined>;
    const id = (name: string) => `email-${content.id}-${name}`;

    function save(event: React.FormEvent) {
        event.preventDefault();
        form.transform((data) => ({ ...data, paragraphs: data.paragraphs.split(/\n\s*\n/) }));
        form.put(`/campaigns/${campaignId}/contents/${content.id}`, {
            preserveScroll: true,
            onSuccess: () => setEditing(false),
        });
    }

    return (
        <PartCard
            campaignId={campaignId}
            part={content.part}
            title={partLabels[content.part]}
            approval={content.approval}
            stale={content.stale}
            version={content.version}
            editable={editable}
            editing={editing}
            onEdit={() => setEditing(!editing)}
        >
            {editing ? (
                <form onSubmit={save} className="grid gap-4">
                    <FormAlert messages={[errors.content]} />
                    <Field id={id('subject')} label="Konu" error={errors.subject}>
                        <input
                            className={inputClass}
                            value={form.data.subject}
                            onChange={(e) => form.setData('subject', e.target.value)}
                        />
                    </Field>
                    <Field id={id('preheader')} label="Ön metin" error={errors.preheader}>
                        <input
                            className={inputClass}
                            value={form.data.preheader}
                            onChange={(e) => form.setData('preheader', e.target.value)}
                        />
                    </Field>
                    <Field id={id('headline')} label="Başlık" error={errors.headline}>
                        <input
                            className={inputClass}
                            value={form.data.headline}
                            onChange={(e) => form.setData('headline', e.target.value)}
                        />
                    </Field>
                    <Field
                        id={id('paragraphs')}
                        label="Paragraflar"
                        hint="Paragrafları boş satırla ayırın."
                        error={errors.paragraphs}
                    >
                        <textarea
                            className={inputClass}
                            rows={8}
                            value={form.data.paragraphs}
                            onChange={(e) => form.setData('paragraphs', e.target.value)}
                        />
                    </Field>
                    <div className="grid gap-4 sm:grid-cols-2">
                        <Field id={id('cta-label')} label="Buton metni" error={errors.cta_label}>
                            <input
                                className={inputClass}
                                value={form.data.cta_label}
                                onChange={(e) => form.setData('cta_label', e.target.value)}
                            />
                        </Field>
                        <Field id={id('cta-url')} label="Buton linki" error={errors.cta_url}>
                            <input
                                inputMode="url"
                                className={inputClass}
                                value={form.data.cta_url}
                                onChange={(e) => form.setData('cta_url', e.target.value)}
                            />
                        </Field>
                    </div>
                    <FormActions processing={form.processing} onCancel={() => setEditing(false)} />
                </form>
            ) : (
                blocks && (
                    <div className="flex flex-col gap-3">
                        <dl className="grid gap-1.5 rounded-md border border-line bg-subtle px-4 py-3 text-sm">
                            <div className="flex gap-3">
                                <dt className="w-16 shrink-0 text-ink-subtle">Konu</dt>
                                <dd className="font-medium">{blocks.subject}</dd>
                            </div>
                            <div className="flex gap-3">
                                <dt className="w-16 shrink-0 text-ink-subtle">Ön metin</dt>
                                <dd className="text-ink-muted">{blocks.preheader}</dd>
                            </div>
                        </dl>
                        {content.html && (
                            <iframe
                                title={`${partLabels[content.part]} önizlemesi`}
                                sandbox=""
                                srcDoc={content.html}
                                className="h-[520px] w-full rounded-md border border-line bg-white"
                            />
                        )}
                    </div>
                )
            )}
        </PartCard>
    );
}
