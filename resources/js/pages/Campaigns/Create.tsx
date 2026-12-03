import { Form } from '@inertiajs/react';

import AppLayout from '../../layouts/AppLayout';

export default function Create() {
    return (
        <AppLayout title="Yeni kampanya">
            <Form
                action="/campaigns"
                method="post"
                className="flex flex-col gap-4 rounded-lg border border-stone-200 bg-white p-6"
            >
                {({ errors, processing }) => (
                    <>
                        <label htmlFor="brief" className="font-medium">
                            Kampanya isteği
                        </label>
                        <p className="text-sm text-stone-500">
                            Ne istediğinizi doğal dille yazın: kime, hangi kanaldan, hangi teklifle, ne zamana kadar.
                            Claude bir plan, hedef segment ve SMS/e-posta içeriği hazırlar; eksik bilgi varsa sorar. Siz
                            onaylamadan hiçbir şey gönderilmez.
                        </p>
                        <textarea
                            id="brief"
                            name="brief"
                            rows={6}
                            placeholder="Örn. Son 30 günde sepete ürün ekleyip almayan müşterilere hafta sonuna kadar geçerli %15 indirim kodu (SEPET15) ile SMS gönderelim."
                            className="w-full rounded-md border border-stone-300 px-3 py-2 text-sm"
                        />
                        {errors.brief && <p className="text-sm text-red-600">{errors.brief}</p>}
                        <div>
                            <button
                                type="submit"
                                disabled={processing}
                                className="rounded-md bg-stone-900 px-4 py-2 text-sm font-medium text-white hover:bg-stone-700 disabled:opacity-50"
                            >
                                Oluştur
                            </button>
                        </div>
                    </>
                )}
            </Form>
        </AppLayout>
    );
}
