import { Form } from '@inertiajs/react';

import AppLayout from '../../layouts/AppLayout';

type Model = 'claude-opus-5-5' | 'claude-sonnet-5-5' | 'claude-haiku-5-5';

interface ModelOption {
    value: Model;
    label: string;
    price: string;
    description: string;
}

interface Props {
    settings: { model: Model; fallback: Model | '' };
    models: ModelOption[];
    usage: { model: string; calls: number; cost: string }[] | null;
}

export default function AI({ settings, models, usage }: Props) {
    return (
        <AppLayout title="AI ayarları">
            <Form action="/settings/ai" method="put" className="flex flex-col gap-6">
                {({ errors, processing }) => (
                    <>
                        <section className="rounded-lg border border-stone-200 bg-white p-6">
                            <h2 className="font-medium">Model</h2>
                            <p className="mt-1 text-sm text-stone-500">
                                Plan, segment, içerik ve özet adımları bu modelle üretilir. Değişiklik bir sonraki
                                çağrıdan itibaren geçerlidir. Fiyatlar 1 milyon token başına girdi / çıktı.
                            </p>
                            <div className="mt-4 grid gap-3 sm:grid-cols-3">
                                {models.map((option) => (
                                    <label
                                        key={option.value}
                                        className="flex cursor-pointer flex-col gap-2 rounded-md border border-stone-200 p-4 transition has-checked:border-stone-900 has-checked:ring-1 has-checked:ring-stone-900"
                                    >
                                        <span className="flex items-center gap-2">
                                            <input
                                                type="radio"
                                                name="model"
                                                value={option.value}
                                                defaultChecked={option.value === settings.model}
                                                className="accent-stone-900"
                                            />
                                            <span className="text-sm font-medium">{option.label}</span>
                                        </span>
                                        <span className="text-xs font-medium text-stone-700">{option.price}</span>
                                        <span className="text-xs text-stone-500">{option.description}</span>
                                    </label>
                                ))}
                            </div>
                            {errors.model && <p className="mt-2 text-sm text-red-600">{errors.model}</p>}
                        </section>

                        <section className="rounded-lg border border-stone-200 bg-white p-6">
                            <h2 className="font-medium">Yedek model</h2>
                            <p className="mt-1 text-sm text-stone-500">
                                Ana model isteği reddederse ya da tekrar denemelere rağmen ulaşılamazsa istek bu modelle
                                bir kez daha denenir. Ana modelle aynı seçilirse yedek kapalı sayılır.
                            </p>
                            <select
                                name="fallback"
                                defaultValue={settings.fallback}
                                className="mt-4 w-full max-w-xs rounded-md border border-stone-300 bg-white px-3 py-2 text-sm"
                            >
                                {models.map((option) => (
                                    <option key={option.value} value={option.value}>
                                        {option.label}
                                    </option>
                                ))}
                                <option value="">Kapalı</option>
                            </select>
                            {errors.fallback && <p className="mt-2 text-sm text-red-600">{errors.fallback}</p>}
                        </section>

                        <div>
                            <button
                                type="submit"
                                disabled={processing}
                                className="rounded-md bg-stone-900 px-4 py-2 text-sm font-medium text-white transition hover:bg-stone-700 disabled:opacity-50"
                            >
                                {processing ? 'Kaydediliyor…' : 'Kaydet'}
                            </button>
                        </div>
                    </>
                )}
            </Form>

            <section className="rounded-lg border border-stone-200 bg-white p-6">
                <h2 className="font-medium">Son 30 gün</h2>
                {usage && usage.length > 0 ? (
                    <table className="mt-4 w-full text-left text-sm">
                        <thead className="text-stone-500">
                            <tr>
                                <th className="py-2 font-normal">Model</th>
                                <th className="py-2 font-normal">Çağrı</th>
                                <th className="py-2 font-normal">Maliyet (USD)</th>
                            </tr>
                        </thead>
                        <tbody className="divide-y divide-stone-100">
                            {usage.map((row) => (
                                <tr key={row.model}>
                                    <td className="py-2">{row.model}</td>
                                    <td className="py-2">{row.calls}</td>
                                    <td className="py-2">{row.cost}</td>
                                </tr>
                            ))}
                        </tbody>
                    </table>
                ) : (
                    <p className="mt-1 text-sm text-stone-500">Henüz AI çağrısı yok.</p>
                )}
            </section>
        </AppLayout>
    );
}
