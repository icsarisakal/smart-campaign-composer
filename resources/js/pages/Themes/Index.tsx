import { Form, Link } from '@inertiajs/react';
import { Copy, Palette, Pencil, Star } from 'lucide-react';

import { formatDateTime } from '../../components/charts/format';
import Badge from '../../components/ui/Badge';
import Button, { buttonClass } from '../../components/ui/Button';
import Card, { cardClass } from '../../components/ui/Card';
import Field, { inputClass } from '../../components/ui/Field';
import AppLayout from '../../layouts/AppLayout';

interface Theme {
    id: number;
    name: string;
    is_default: boolean;
    updated_at: string;
}

export default function Index({ themes }: { themes: Theme[] }) {
    return (
        <AppLayout
            title="E-posta temaları"
            description="Kampanya e-postaları varsayılan temaya yerleştirilir. Temayı elle ya da Claude ile sohbet ederek düzenleyebilirsiniz; her değişiklik bir sürüm olarak saklanır."
        >
            <ul className={`${cardClass} divide-y divide-line overflow-hidden`}>
                {themes.map((theme) => (
                    <li key={theme.id} className="flex flex-wrap items-center justify-between gap-4 px-5 py-4 sm:px-6">
                        <div className="flex min-w-0 items-center gap-3">
                            <span className="flex size-9 shrink-0 items-center justify-center rounded-md bg-subtle text-ink-subtle">
                                <Palette aria-hidden className="size-4" />
                            </span>
                            <div className="min-w-0">
                                <div className="flex flex-wrap items-center gap-2">
                                    <Link
                                        href={`/themes/${theme.id}`}
                                        className="font-medium underline-offset-2 hover:text-primary-ink hover:underline"
                                    >
                                        {theme.name}
                                    </Link>
                                    {theme.is_default && (
                                        <Badge tone="primary" icon={Star}>
                                            Varsayılan
                                        </Badge>
                                    )}
                                </div>
                                <p className="text-xs text-ink-subtle">
                                    Son değişiklik {formatDateTime(theme.updated_at, 'short')}
                                </p>
                            </div>
                        </div>
                        <div className="flex gap-2">
                            {!theme.is_default && (
                                <Form action={`/themes/${theme.id}/default`} method="post">
                                    {({ processing }) => (
                                        <Button
                                            type="submit"
                                            variant="ghost"
                                            size="sm"
                                            icon={Star}
                                            loading={processing}
                                        >
                                            Varsayılan yap
                                        </Button>
                                    )}
                                </Form>
                            )}
                            <Link href={`/themes/${theme.id}`} className={buttonClass('secondary', 'sm')}>
                                <Pencil aria-hidden className="size-3.5" />
                                Düzenle
                            </Link>
                        </div>
                    </li>
                ))}
            </ul>

            <Card title="Yeni tema" description="Varsayılan temanın bir kopyasıyla başlar." className="max-w-xl">
                <Form action="/themes" method="post" className="flex flex-wrap items-end gap-3">
                    {({ errors, processing }) => (
                        <>
                            <Field id="theme-name" label="Tema adı" error={errors.name} className="min-w-56 flex-1">
                                <input name="name" placeholder="Örn. Bayram teması" className={inputClass} />
                            </Field>
                            <Button type="submit" variant="secondary" icon={Copy} loading={processing}>
                                Varsayılandan kopyala
                            </Button>
                        </>
                    )}
                </Form>
            </Card>
        </AppLayout>
    );
}
