import { Form } from '@inertiajs/react';
import { Save } from 'lucide-react';

import Button from '../../components/ui/Button';
import Card from '../../components/ui/Card';
import Field, { inputClass } from '../../components/ui/Field';
import AppLayout from '../../layouts/AppLayout';

interface Props {
    settings: { name: string; site_url: string; sms_opt_out: string; unsubscribe_url: string };
    optOut: { encoding: string; characters: number };
}

const fields = [
    { name: 'name', label: 'Marka adı', hint: 'SMS ve e-postalarda gönderen olarak geçer.', inputMode: 'text' },
    {
        name: 'site_url',
        label: 'Site adresi',
        hint: 'E-postalardaki buton linkleri bu adreste olmalı (https).',
        inputMode: 'url',
    },
    {
        name: 'sms_opt_out',
        label: 'SMS ret metni',
        hint: "Her SMS'in sonuna eklenir ve 2 parça sınırına dahildir. Yalnızca GSM-7 karakterleri kullanın (ş, ğ, ı, İ, ç yerine s, g, i, I, c).",
        inputMode: 'text',
    },
    {
        name: 'unsubscribe_url',
        label: 'Abonelikten çıkma adresi',
        hint: 'E-posta temasının altbilgisindeki link.',
        inputMode: 'url',
    },
] as const;

export default function Brand({ settings, optOut }: Props) {
    return (
        <AppLayout title="Marka ayarları" description="Gönderilen her mesajda kullanılan marka bilgileri.">
            <Card className="max-w-3xl">
                <Form action="/settings/brand" method="put" className="flex flex-col gap-5">
                    {({ errors, processing }) => (
                        <>
                            {fields.map((field) => (
                                <Field
                                    key={field.name}
                                    id={field.name}
                                    label={field.label}
                                    error={errors[field.name]}
                                    hint={
                                        <>
                                            {field.hint}
                                            {field.name === 'sms_opt_out' &&
                                                ` Şu an ${optOut.characters} karakter (${optOut.encoding.toUpperCase()}).`}
                                        </>
                                    }
                                >
                                    <input
                                        name={field.name}
                                        inputMode={field.inputMode}
                                        defaultValue={settings[field.name]}
                                        className={inputClass}
                                    />
                                </Field>
                            ))}
                            <div>
                                <Button type="submit" icon={Save} loading={processing}>
                                    {processing ? 'Kaydediliyor…' : 'Kaydet'}
                                </Button>
                            </div>
                        </>
                    )}
                </Form>
            </Card>
        </AppLayout>
    );
}
