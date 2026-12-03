import { router, useForm } from '@inertiajs/react';

import type { Campaign } from './types';

// SchedulePanel approves and schedules a draft, or reschedules, reverts and cancels a
// scheduled campaign. Times are picked in Turkey time.
export default function SchedulePanel({
    campaign,
    missing,
    onCommand,
}: {
    campaign: Campaign;
    missing: string[];
    onCommand: () => void;
}) {
    const form = useForm({ when: 'now', scheduled_at: '' });
    const scheduled = campaign.status === 'scheduled';
    const finished = campaign.status === 'cancelled' || campaign.status === 'sent';

    function submit(event: React.FormEvent) {
        event.preventDefault();
        const options = { preserveScroll: true, onSuccess: onCommand };
        if (scheduled) {
            form.put(`/campaigns/${campaign.id}/schedule`, options);
        } else {
            form.post(`/campaigns/${campaign.id}/schedule`, options);
        }
    }

    function revert() {
        router.delete(`/campaigns/${campaign.id}/schedule`, { preserveScroll: true, onSuccess: onCommand });
    }

    function cancel() {
        if (window.confirm('Kampanya iptal edilsin mi? Bu geri alınamaz.')) {
            router.post(`/campaigns/${campaign.id}/cancellation`, {}, { preserveScroll: true });
        }
    }

    if (finished) {
        return null;
    }

    return (
        <section className="flex flex-col gap-4 rounded-lg border border-stone-200 bg-white p-6">
            <h2 className="font-medium">
                {campaign.sending_started ? 'Gönderiliyor' : scheduled ? 'Planlandı' : 'Onay ve planlama'}
            </h2>

            {campaign.sending_started && (
                <p className="text-sm">Gönderim başladı; kampanya artık yalnızca iptal edilebilir.</p>
            )}

            {scheduled && !campaign.sending_started && campaign.scheduled_at && (
                <p className="text-sm">
                    Gönderim zamanı:{' '}
                    <strong>
                        {new Date(campaign.scheduled_at).toLocaleString('tr-TR', { timeZone: 'Europe/Istanbul' })}
                    </strong>
                    . İçerik kilitli; değiştirmek için taslağa geri alın.
                </p>
            )}

            {!scheduled && missing.length > 0 && (
                <ul className="list-inside list-disc text-sm text-stone-600">
                    {missing.map((m) => (
                        <li key={m}>{m}</li>
                    ))}
                </ul>
            )}

            {((scheduled && !campaign.sending_started) || campaign.stage === 'review') && (
                <form onSubmit={submit} className="flex flex-wrap items-end gap-3 text-sm">
                    <label className="flex items-center gap-1">
                        <input
                            type="radio"
                            name="when"
                            checked={form.data.when === 'now'}
                            onChange={() => form.setData('when', 'now')}
                        />
                        Hemen
                    </label>
                    <label className="flex items-center gap-1">
                        <input
                            type="radio"
                            name="when"
                            checked={form.data.when === 'later'}
                            onChange={() => form.setData('when', 'later')}
                        />
                        Şu zamanda
                    </label>
                    {form.data.when === 'later' && (
                        <input
                            type="datetime-local"
                            value={form.data.scheduled_at}
                            onChange={(e) => form.setData('scheduled_at', e.target.value)}
                            className="rounded-md border border-stone-300 px-2 py-1"
                        />
                    )}
                    <button
                        type="submit"
                        disabled={form.processing || (!scheduled && missing.length > 0)}
                        className="rounded-md bg-emerald-700 px-4 py-2 font-medium text-white hover:bg-emerald-600 disabled:opacity-40"
                    >
                        {scheduled ? 'Zamanı değiştir' : 'Onayla ve planla'}
                    </button>
                </form>
            )}
            {Object.values(form.errors).map((error) => (
                <p key={error} className="text-sm whitespace-pre-line text-red-600">
                    {error}
                </p>
            ))}

            <div className="flex gap-2 text-sm">
                {scheduled && !campaign.sending_started && (
                    <button
                        type="button"
                        onClick={revert}
                        className="rounded-md border border-stone-300 px-3 py-1.5 hover:bg-stone-50"
                    >
                        Taslağa geri al
                    </button>
                )}
                <button
                    type="button"
                    onClick={cancel}
                    className="rounded-md border border-red-300 px-3 py-1.5 text-red-700 hover:bg-red-50"
                >
                    İptal et
                </button>
            </div>
        </section>
    );
}
