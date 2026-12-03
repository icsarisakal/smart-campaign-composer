import { Form, Link } from '@inertiajs/react';

import AppLayout from '../../layouts/AppLayout';

interface Theme {
    id: number;
    name: string;
    is_default: boolean;
    updated_at: string;
}

export default function Index({ themes }: { themes: Theme[] }) {
    return (
        <AppLayout title="E-posta temaları">
            <p className="-mt-3 text-sm text-stone-500">
                Kampanya e-postaları varsayılan temaya yerleştirilir. Temayı elle ya da Claude ile sohbet ederek
                düzenleyebilirsiniz; her değişiklik bir sürüm olarak saklanır.
            </p>

            <section className="divide-y divide-stone-100 rounded-lg border border-stone-200 bg-white">
                {themes.map((theme) => (
                    <div key={theme.id} className="flex items-center justify-between gap-4 px-6 py-4">
                        <div>
                            <Link href={`/themes/${theme.id}`} className="font-medium hover:underline">
                                {theme.name}
                            </Link>
                            {theme.is_default && (
                                <span className="ml-2 rounded bg-stone-900 px-2 py-0.5 text-xs text-white">
                                    Varsayılan
                                </span>
                            )}
                            <p className="text-xs text-stone-500">
                                Son değişiklik {new Date(theme.updated_at).toLocaleString('tr-TR')}
                            </p>
                        </div>
                        <div className="flex gap-2">
                            {!theme.is_default && (
                                <Form action={`/themes/${theme.id}/default`} method="post">
                                    {({ processing }) => (
                                        <button
                                            type="submit"
                                            disabled={processing}
                                            className="rounded-md border border-stone-300 px-3 py-1.5 text-sm hover:bg-stone-50"
                                        >
                                            Varsayılan yap
                                        </button>
                                    )}
                                </Form>
                            )}
                            <Link
                                href={`/themes/${theme.id}`}
                                className="rounded-md bg-stone-900 px-3 py-1.5 text-sm text-white hover:bg-stone-700"
                            >
                                Düzenle
                            </Link>
                        </div>
                    </div>
                ))}
            </section>

            <Form action="/themes" method="post" className="flex flex-wrap items-start gap-3">
                {({ errors, processing }) => (
                    <>
                        <div>
                            <input
                                name="name"
                                placeholder="Yeni tema adı"
                                className="rounded-md border border-stone-300 px-3 py-2 text-sm"
                            />
                            {errors.name && <p className="mt-1 text-sm text-red-600">{errors.name}</p>}
                        </div>
                        <button
                            type="submit"
                            disabled={processing}
                            className="rounded-md border border-stone-300 bg-white px-4 py-2 text-sm hover:bg-stone-50"
                        >
                            Varsayılandan kopyala
                        </button>
                    </>
                )}
            </Form>
        </AppLayout>
    );
}
