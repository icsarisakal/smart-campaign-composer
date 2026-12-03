import { useForm } from '@inertiajs/react';
import { useState } from 'react';

import PartCard from './PartCard';
import { partLabels, type Content } from './types';

const input = 'w-full rounded-md border border-stone-300 px-3 py-2 text-sm';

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
            onEdit={() => setEditing(!editing)}
        >
            {editing ? (
                <form onSubmit={save} className="flex flex-col gap-3">
                    <textarea
                        value={form.data.body_text}
                        onChange={(e) => form.setData('body_text', e.target.value)}
                        rows={4}
                        className={input}
                    />
                    <p className="text-xs text-stone-500">
                        Ret metni otomatik eklenir. Yalnızca {'{{ad}}'} yer tutucusu kullanılabilir. ş, ğ, ı, İ, ç
                        mesajı 70 karakterlik UCS-2&apos;ye düşürür.
                    </p>
                    {(form.errors as Record<string, string | undefined>).content && (
                        <p className="text-sm whitespace-pre-line text-red-600">
                            {(form.errors as Record<string, string | undefined>).content}
                        </p>
                    )}
                    <div>
                        <button
                            type="submit"
                            disabled={form.processing}
                            className="rounded-md bg-stone-900 px-4 py-2 text-sm text-white hover:bg-stone-700"
                        >
                            Kaydet
                        </button>
                    </div>
                </form>
            ) : (
                sms && (
                    <div className="flex flex-col gap-2">
                        <p className="rounded-md bg-stone-50 p-3 text-sm whitespace-pre-line">{sms.message}</p>
                        <p className={`text-xs ${sms.info.parts > 2 ? 'text-red-600' : 'text-stone-500'}`}>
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
            onEdit={() => setEditing(!editing)}
        >
            {editing ? (
                <form onSubmit={save} className="grid gap-3 text-sm">
                    <label className="grid gap-1">
                        Konu
                        <input
                            className={input}
                            value={form.data.subject}
                            onChange={(e) => form.setData('subject', e.target.value)}
                        />
                    </label>
                    <label className="grid gap-1">
                        Ön metin
                        <input
                            className={input}
                            value={form.data.preheader}
                            onChange={(e) => form.setData('preheader', e.target.value)}
                        />
                    </label>
                    <label className="grid gap-1">
                        Başlık
                        <input
                            className={input}
                            value={form.data.headline}
                            onChange={(e) => form.setData('headline', e.target.value)}
                        />
                    </label>
                    <label className="grid gap-1">
                        Paragraflar (boş satırla ayırın)
                        <textarea
                            className={input}
                            rows={8}
                            value={form.data.paragraphs}
                            onChange={(e) => form.setData('paragraphs', e.target.value)}
                        />
                    </label>
                    <div className="grid gap-3 sm:grid-cols-2">
                        <label className="grid gap-1">
                            Buton metni
                            <input
                                className={input}
                                value={form.data.cta_label}
                                onChange={(e) => form.setData('cta_label', e.target.value)}
                            />
                        </label>
                        <label className="grid gap-1">
                            Buton linki
                            <input
                                className={input}
                                value={form.data.cta_url}
                                onChange={(e) => form.setData('cta_url', e.target.value)}
                            />
                        </label>
                    </div>
                    {(form.errors as Record<string, string | undefined>).content && (
                        <p className="whitespace-pre-line text-red-600">
                            {(form.errors as Record<string, string | undefined>).content}
                        </p>
                    )}
                    <div>
                        <button
                            type="submit"
                            disabled={form.processing}
                            className="rounded-md bg-stone-900 px-4 py-2 text-white hover:bg-stone-700"
                        >
                            Kaydet
                        </button>
                    </div>
                </form>
            ) : (
                blocks && (
                    <div className="flex flex-col gap-3">
                        <div className="text-sm">
                            <p>
                                <span className="text-stone-500">Konu:</span> {blocks.subject}
                            </p>
                            <p>
                                <span className="text-stone-500">Ön metin:</span> {blocks.preheader}
                            </p>
                        </div>
                        {content.html && (
                            <iframe
                                title={`${partLabels[content.part]} önizlemesi`}
                                sandbox=""
                                srcDoc={content.html}
                                className="h-[520px] w-full rounded border border-stone-100"
                            />
                        )}
                    </div>
                )
            )}
        </PartCard>
    );
}
