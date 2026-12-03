import { Form, useForm } from '@inertiajs/react';
import { useState } from 'react';

import AppLayout from '../../layouts/AppLayout';

interface Revision {
    id: number;
    source: 'chat' | 'manual';
    chat_prompt: string | null;
    created_at: string;
}

interface Props {
    theme: { id: number; name: string; is_default: boolean };
    html: string;
    css: string;
    preview: string;
    revisions: Revision[];
    model: string;
}

export default function Edit({ theme, html, css, preview, revisions, model }: Props) {
    const [draftPreview, setDraftPreview] = useState<string | null>(null);
    const editor = useForm({ name: theme.name, html, css });
    const chat = useForm({ request: '' });

    function save(event: React.FormEvent) {
        event.preventDefault();
        editor.put(`/themes/${theme.id}`, { preserveScroll: true, onSuccess: () => setDraftPreview(null) });
    }

    function previewDraft() {
        editor.post(`/themes/${theme.id}/previews`, {
            preserveState: true,
            preserveScroll: true,
            onFlash: (flash) => {
                if (typeof flash.preview === 'string') setDraftPreview(flash.preview);
            },
        });
    }

    function ask(event: React.FormEvent) {
        event.preventDefault();
        chat.post(`/themes/${theme.id}/chat`, {
            preserveScroll: true,
            onSuccess: () => {
                chat.reset();
                setDraftPreview(null);
            },
        });
    }

    return (
        <AppLayout title={theme.name}>
            <div className="grid gap-6 lg:grid-cols-2">
                <div className="flex flex-col gap-6">
                    <form
                        onSubmit={ask}
                        className="flex flex-col gap-3 rounded-lg border border-stone-200 bg-white p-6"
                    >
                        <h2 className="font-medium">Claude ile düzenle</h2>
                        <p className="text-sm text-stone-500">
                            Ne değişsin, yazın; {model} temayı günceller ve yeni bir sürüm kaydeder.
                        </p>
                        <textarea
                            value={chat.data.request}
                            onChange={(e) => chat.setData('request', e.target.value)}
                            rows={3}
                            placeholder="Örn. butonları turuncu yap, başlığın altına ince bir çizgi ekle"
                            className="w-full rounded-md border border-stone-300 px-3 py-2 text-sm"
                        />
                        {chat.errors.request && (
                            <p className="text-sm whitespace-pre-line text-red-600">{chat.errors.request}</p>
                        )}
                        <div>
                            <button
                                type="submit"
                                disabled={chat.processing}
                                className="rounded-md bg-stone-900 px-4 py-2 text-sm font-medium text-white hover:bg-stone-700 disabled:opacity-50"
                            >
                                {chat.processing ? 'Claude düzenliyor…' : 'Uygula'}
                            </button>
                        </div>
                    </form>

                    <form
                        onSubmit={save}
                        className="flex flex-col gap-3 rounded-lg border border-stone-200 bg-white p-6"
                    >
                        <h2 className="font-medium">Elle düzenle</h2>
                        <input
                            value={editor.data.name}
                            onChange={(e) => editor.setData('name', e.target.value)}
                            className="rounded-md border border-stone-300 px-3 py-2 text-sm"
                        />
                        {editor.errors.name && <p className="text-sm text-red-600">{editor.errors.name}</p>}
                        <label className="text-sm text-stone-500" htmlFor="html">
                            HTML (Go şablonu)
                        </label>
                        <textarea
                            id="html"
                            value={editor.data.html}
                            onChange={(e) => editor.setData('html', e.target.value)}
                            rows={14}
                            spellCheck={false}
                            className="w-full rounded-md border border-stone-300 px-3 py-2 font-mono text-xs"
                        />
                        {editor.errors.html && (
                            <p className="text-sm whitespace-pre-line text-red-600">{editor.errors.html}</p>
                        )}
                        <label className="text-sm text-stone-500" htmlFor="css">
                            CSS
                        </label>
                        <textarea
                            id="css"
                            value={editor.data.css}
                            onChange={(e) => editor.setData('css', e.target.value)}
                            rows={10}
                            spellCheck={false}
                            className="w-full rounded-md border border-stone-300 px-3 py-2 font-mono text-xs"
                        />
                        <div className="flex gap-2">
                            <button
                                type="button"
                                onClick={previewDraft}
                                disabled={editor.processing}
                                className="rounded-md border border-stone-300 px-4 py-2 text-sm hover:bg-stone-50"
                            >
                                Önizle
                            </button>
                            <button
                                type="submit"
                                disabled={editor.processing}
                                className="rounded-md bg-stone-900 px-4 py-2 text-sm font-medium text-white hover:bg-stone-700 disabled:opacity-50"
                            >
                                Kaydet
                            </button>
                        </div>
                    </form>
                </div>

                <div className="flex flex-col gap-6">
                    <section className="rounded-lg border border-stone-200 bg-white p-4">
                        <div className="mb-3 flex items-center justify-between">
                            <h2 className="font-medium">Önizleme</h2>
                            {draftPreview && <span className="text-xs text-amber-700">Kaydedilmemiş değişiklik</span>}
                        </div>
                        <iframe
                            title="Tema önizlemesi"
                            sandbox=""
                            srcDoc={draftPreview ?? preview}
                            className="h-[640px] w-full rounded border border-stone-100"
                        />
                    </section>

                    <section className="rounded-lg border border-stone-200 bg-white p-6">
                        <h2 className="font-medium">Sürüm geçmişi</h2>
                        <ul className="mt-3 divide-y divide-stone-100 text-sm">
                            {revisions.map((revision, index) => (
                                <li key={revision.id} className="flex items-start justify-between gap-4 py-3">
                                    <div>
                                        <p>
                                            <span className="font-medium">#{revision.id}</span>{' '}
                                            <span className="text-stone-500">
                                                {revision.source === 'chat' ? 'Claude' : 'Elle'} ·{' '}
                                                {new Date(revision.created_at).toLocaleString('tr-TR')}
                                            </span>
                                        </p>
                                        {revision.chat_prompt && (
                                            <p className="text-stone-600">{revision.chat_prompt}</p>
                                        )}
                                    </div>
                                    {index === 0 ? (
                                        <span className="text-xs text-stone-400">Güncel</span>
                                    ) : (
                                        <Form
                                            action={`/themes/${theme.id}/revisions/${revision.id}/restore`}
                                            method="post"
                                        >
                                            {({ processing }) => (
                                                <button
                                                    type="submit"
                                                    disabled={processing}
                                                    className="rounded-md border border-stone-300 px-2 py-1 text-xs hover:bg-stone-50"
                                                >
                                                    Geri yükle
                                                </button>
                                            )}
                                        </Form>
                                    )}
                                </li>
                            ))}
                        </ul>
                    </section>
                </div>
            </div>
        </AppLayout>
    );
}
