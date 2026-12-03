import { Form } from '@inertiajs/react';

import AppLayout from '../../layouts/AppLayout';

interface Props {
    settings: { name: string; site_url: string; sms_opt_out: string; unsubscribe_url: string };
    optOut: { encoding: string; characters: number };
}

const fields = [
    { name: 'name', label: 'Marka adı', hint: 'SMS ve e-postalarda gönderen olarak geçer.' },
    { name: 'site_url', label: 'Site adresi', hint: 'E-postalardaki buton linkleri bu adreste olmalı (https).' },
    {
        name: 'sms_opt_out',
        label: 'SMS ret metni',
        hint: "Her SMS'in sonuna eklenir ve 2 parça sınırına dahildir. Yalnızca GSM-7 karakterleri kullanın (ş, ğ, ı, İ, ç yerine s, g, i, I, c).",
    },
    { name: 'unsubscribe_url', label: 'Abonelikten çıkma adresi', hint: 'E-posta temasının altbilgisindeki link.' },
] as const;

export default function Brand({ settings, optOut }: Props) {
    return (
        <AppLayout title="Marka ayarları">
            <Form
                action="/settings/brand"
                method="put"
                className="flex flex-col gap-5 rounded-lg border border-stone-200 bg-white p-6"
            >
                {({ errors, processing }) => (
                    <>
                        {fields.map((field) => (
                            <div key={field.name} className="flex flex-col gap-1">
                                <label htmlFor={field.name} className="text-sm font-medium">
                                    {field.label}
                                </label>
                                <input
                                    id={field.name}
                                    name={field.name}
                                    defaultValue={settings[field.name]}
                                    className="rounded-md border border-stone-300 px-3 py-2 text-sm"
                                />
                                <p className="text-xs text-stone-500">
                                    {field.hint}
                                    {field.name === 'sms_opt_out' &&
                                        ` Şu an ${optOut.characters} karakter (${optOut.encoding.toUpperCase()}).`}
                                </p>
                                {errors[field.name] && <p className="text-sm text-red-600">{errors[field.name]}</p>}
                            </div>
                        ))}
                        <div>
                            <button
                                type="submit"
                                disabled={processing}
                                className="rounded-md bg-stone-900 px-4 py-2 text-sm font-medium text-white hover:bg-stone-700 disabled:opacity-50"
                            >
                                {processing ? 'Kaydediliyor…' : 'Kaydet'}
                            </button>
                        </div>
                    </>
                )}
            </Form>
        </AppLayout>
    );
}
