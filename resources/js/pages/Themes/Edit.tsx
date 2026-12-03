import { Form, useForm } from '@inertiajs/react';
import { Bot, Eye, History, RotateCcw, Save, Sparkles, User } from 'lucide-react';
import { useState } from 'react';

import { formatDateTime } from '../../components/charts/format';
import Badge from '../../components/ui/Badge';
import Button from '../../components/ui/Button';
import Card from '../../components/ui/Card';
import Field, { inputClass, monoInputClass } from '../../components/ui/Field';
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
    const [previewing, setPreviewing] = useState(false);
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
            onStart: () => setPreviewing(true),
            onFinish: () => setPreviewing(false),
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
        <AppLayout title={theme.name} titleExtra={theme.is_default && <Badge tone="primary">Varsayılan</Badge>}>
            <div className="grid gap-6 xl:grid-cols-2">
                <div className="flex flex-col gap-6">
                    <Card
                        tone="ai"
                        title={
                            <span className="flex items-center gap-2 text-ai-ink">
                                <Sparkles aria-hidden className="size-4" />
                                Claude ile düzenle
                            </span>
                        }
                        description={`Ne değişsin, yazın; ${model} temayı günceller ve yeni bir sürüm kaydeder.`}
                    >
                        <form onSubmit={ask} className="flex flex-col gap-3">
                            <Field id="theme-request" label="İstek" error={chat.errors.request}>
                                <textarea
                                    value={chat.data.request}
                                    onChange={(e) => chat.setData('request', e.target.value)}
                                    rows={3}
                                    placeholder="Örn. butonları turuncu yap, başlığın altına ince bir çizgi ekle"
                                    className={inputClass}
                                />
                            </Field>
                            <div>
                                <Button type="submit" icon={Sparkles} loading={chat.processing}>
                                    {chat.processing ? 'Claude düzenliyor…' : 'Uygula'}
                                </Button>
                            </div>
                        </form>
                    </Card>

                    <Card title="Elle düzenle">
                        <form onSubmit={save} className="flex flex-col gap-4">
                            <Field id="theme-name" label="Ad" error={editor.errors.name}>
                                <input
                                    value={editor.data.name}
                                    onChange={(e) => editor.setData('name', e.target.value)}
                                    className={inputClass}
                                />
                            </Field>
                            <Field id="html" label="HTML (Go şablonu)" error={editor.errors.html}>
                                <textarea
                                    value={editor.data.html}
                                    onChange={(e) => editor.setData('html', e.target.value)}
                                    rows={14}
                                    spellCheck={false}
                                    className={monoInputClass}
                                />
                            </Field>
                            <Field id="css" label="CSS" error={editor.errors.css}>
                                <textarea
                                    value={editor.data.css}
                                    onChange={(e) => editor.setData('css', e.target.value)}
                                    rows={10}
                                    spellCheck={false}
                                    className={monoInputClass}
                                />
                            </Field>
                            <div className="flex gap-2">
                                <Button
                                    variant="secondary"
                                    icon={Eye}
                                    onClick={previewDraft}
                                    loading={previewing}
                                    disabled={editor.processing}
                                >
                                    Önizle
                                </Button>
                                <Button
                                    type="submit"
                                    icon={Save}
                                    loading={editor.processing && !previewing}
                                    disabled={editor.processing}
                                >
                                    Kaydet
                                </Button>
                            </div>
                        </form>
                    </Card>
                </div>

                <div className="flex flex-col gap-6">
                    <Card
                        title="Önizleme"
                        titleExtra={
                            draftPreview && (
                                <Badge tone="warning" icon={Eye}>
                                    Kaydedilmemiş değişiklik
                                </Badge>
                            )
                        }
                    >
                        <iframe
                            title="Tema önizlemesi"
                            sandbox=""
                            srcDoc={draftPreview ?? preview}
                            className="h-[640px] w-full rounded-md border border-line bg-white"
                        />
                    </Card>

                    <Card
                        title={
                            <span className="flex items-center gap-2">
                                <History aria-hidden className="size-4 text-ink-subtle" />
                                Sürüm geçmişi
                            </span>
                        }
                    >
                        <ul className="divide-y divide-line text-sm">
                            {revisions.map((revision, index) => (
                                <li
                                    key={revision.id}
                                    className="flex items-start justify-between gap-4 py-3 first:pt-0"
                                >
                                    <div className="flex min-w-0 flex-col gap-1">
                                        <p className="flex flex-wrap items-center gap-2">
                                            <span className="font-medium tabular-nums">#{revision.id}</span>
                                            {revision.source === 'chat' ? (
                                                <Badge tone="ai" icon={Bot}>
                                                    Claude
                                                </Badge>
                                            ) : (
                                                <Badge tone="primary" icon={User}>
                                                    Elle
                                                </Badge>
                                            )}
                                            <span className="text-xs text-ink-subtle tabular-nums">
                                                {formatDateTime(revision.created_at, 'short')}
                                            </span>
                                        </p>
                                        {revision.chat_prompt && (
                                            <p className="text-ink-muted">{revision.chat_prompt}</p>
                                        )}
                                    </div>
                                    {index === 0 ? (
                                        <Badge tone="success">Güncel</Badge>
                                    ) : (
                                        <Form
                                            action={`/themes/${theme.id}/revisions/${revision.id}/restore`}
                                            method="post"
                                        >
                                            {({ processing }) => (
                                                <Button
                                                    type="submit"
                                                    variant="ghost"
                                                    size="sm"
                                                    icon={RotateCcw}
                                                    loading={processing}
                                                >
                                                    Geri yükle
                                                </Button>
                                            )}
                                        </Form>
                                    )}
                                </li>
                            ))}
                        </ul>
                    </Card>
                </div>
            </div>
        </AppLayout>
    );
}
