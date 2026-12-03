import { Form } from '@inertiajs/react';
import { ShieldCheck, Sparkles } from 'lucide-react';

import Button from '../../components/ui/Button';
import Card from '../../components/ui/Card';
import Field, { inputClass } from '../../components/ui/Field';
import AppLayout from '../../layouts/AppLayout';

export default function Create() {
    return (
        <AppLayout
            title="Yeni kampanya"
            description="Ne istediğinizi doğal dille yazın: kime, hangi kanaldan, hangi teklifle, ne zamana kadar. Claude bir plan, hedef segment ve SMS/e-posta içeriği hazırlar; eksik bilgi varsa sorar."
        >
            <Card className="max-w-3xl">
                <Form action="/campaigns" method="post" className="flex flex-col gap-5">
                    {({ errors, processing }) => (
                        <>
                            <Field
                                id="brief"
                                label="Kampanya isteği"
                                hint="En az 10 karakter."
                                error={errors.brief}
                                required
                            >
                                <textarea
                                    name="brief"
                                    rows={7}
                                    placeholder="Örn. Son 30 günde sepete ürün ekleyip almayan müşterilere hafta sonuna kadar geçerli %15 indirim kodu (SEPET15) ile SMS gönderelim."
                                    className={`${inputClass} leading-relaxed`}
                                />
                            </Field>
                            <p className="flex items-start gap-2 rounded-md border border-line bg-subtle px-3 py-2 text-sm text-ink-muted">
                                <ShieldCheck aria-hidden className="mt-0.5 size-4 shrink-0 text-success" />
                                Siz onaylamadan hiçbir şey gönderilmez. Her parçayı ayrı ayrı inceleyip
                                düzenleyebilirsiniz.
                            </p>
                            <div>
                                <Button type="submit" icon={Sparkles} loading={processing}>
                                    {processing ? 'Oluşturuluyor…' : 'Claude ile hazırla'}
                                </Button>
                            </div>
                        </>
                    )}
                </Form>
            </Card>
        </AppLayout>
    );
}
