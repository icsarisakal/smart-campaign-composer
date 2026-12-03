import { router, useForm } from '@inertiajs/react';
import { Ban, CalendarCheck, CircleCheck, TriangleAlert, Undo2 } from 'lucide-react';
import { useState } from 'react';

import { formatDateTime } from '../charts/format';
import { useAppAbility } from '../../abilities';
import Button from '../ui/Button';
import ConfirmDialog from '../ui/ConfirmDialog';
import { FieldError, FormAlert, inputClass } from '../ui/Field';
import type { Campaign } from './types';

// SchedulePanel approves and schedules a draft, or reschedules, reverts and cancels a
// scheduled campaign. Times are picked in Turkey time. While there is something to
// decide, it sticks to the bottom of wide screens so the decision is always in reach.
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
    const [confirmCancel, setConfirmCancel] = useState(false);
    const [busy, setBusy] = useState<'revert' | 'cancel' | null>(null);
    const canSend = useAppAbility().can('send', 'Campaign');
    const scheduled = campaign.status === 'scheduled';
    const finished = campaign.status === 'cancelled' || campaign.status === 'sent';
    const deciding = (scheduled && !campaign.sending_started) || campaign.stage === 'review';
    const errors = form.errors as Record<string, string | undefined>;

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
        router.delete(`/campaigns/${campaign.id}/schedule`, {
            preserveScroll: true,
            onStart: () => setBusy('revert'),
            onFinish: () => setBusy(null),
            onSuccess: onCommand,
        });
    }

    function cancel() {
        router.post(
            `/campaigns/${campaign.id}/cancellation`,
            {},
            {
                preserveScroll: true,
                onStart: () => setBusy('cancel'),
                onFinish: () => {
                    setBusy(null);
                    setConfirmCancel(false);
                },
            },
        );
    }

    if (finished) {
        return null;
    }
    if (!canSend) {
        return (
            <section className="rounded-lg border border-line bg-surface p-5 text-sm text-ink-muted shadow-xs sm:p-6">
                Planlama ve gönderim kararlarını gönderim yetkisi olan kullanıcılar verir.
            </section>
        );
    }

    const title = campaign.sending_started ? 'Gönderiliyor' : scheduled ? 'Planlandı' : 'Onay ve planlama';
    const blocked = !scheduled && missing.length > 0;

    return (
        <section
            aria-labelledby="schedule-title"
            className={`z-20 flex flex-col gap-4 rounded-lg border border-line bg-surface p-5 sm:p-6 ${
                deciding ? 'shadow-lg lg:sticky lg:bottom-4' : 'shadow-xs'
            }`}
        >
            <div className="flex flex-col gap-4 lg:flex-row lg:items-start lg:justify-between">
                <div className="flex min-w-0 flex-col gap-2">
                    <h2 id="schedule-title" className="text-base font-semibold">
                        {title}
                    </h2>

                    {campaign.sending_started && (
                        <p className="text-sm text-ink-muted">
                            Gönderim başladı; kampanya artık yalnızca iptal edilebilir.
                        </p>
                    )}

                    {scheduled && !campaign.sending_started && campaign.scheduled_at && (
                        <p className="flex items-start gap-2 text-sm text-ink-muted">
                            <CalendarCheck aria-hidden className="mt-0.5 size-4 shrink-0 text-info" />
                            <span>
                                Gönderim zamanı{' '}
                                <strong className="font-semibold text-ink">
                                    {formatDateTime(campaign.scheduled_at)}
                                </strong>
                                . İçerik kilitli; değiştirmek için taslağa geri alın.
                            </span>
                        </p>
                    )}

                    {!scheduled && campaign.stage === 'review' && missing.length === 0 && (
                        <p className="flex items-center gap-2 text-sm text-success-ink">
                            <CircleCheck aria-hidden className="size-4 shrink-0" />
                            Bütün parçalar onaylandı. Kampanya planlanabilir.
                        </p>
                    )}

                    {blocked && (
                        <div className="flex items-start gap-2 text-sm text-warning-ink">
                            <TriangleAlert aria-hidden className="mt-0.5 size-4 shrink-0" />
                            <div>
                                <p className="font-medium">Planlamadan önce:</p>
                                <ul className="mt-1 list-inside list-disc text-ink-muted">
                                    {missing.map((m) => (
                                        <li key={m}>{m}</li>
                                    ))}
                                </ul>
                            </div>
                        </div>
                    )}
                </div>

                {deciding && (
                    <form onSubmit={submit} className="flex flex-col gap-3 lg:items-end">
                        <fieldset className="flex flex-wrap items-center gap-x-4 gap-y-2 text-sm">
                            <legend className="sr-only">Gönderim zamanı</legend>
                            <label className="flex items-center gap-2">
                                <input
                                    type="radio"
                                    name="when"
                                    checked={form.data.when === 'now'}
                                    onChange={() => form.setData('when', 'now')}
                                    className="size-4"
                                />
                                Hemen
                            </label>
                            <label className="flex items-center gap-2">
                                <input
                                    type="radio"
                                    name="when"
                                    checked={form.data.when === 'later'}
                                    onChange={() => form.setData('when', 'later')}
                                    className="size-4"
                                />
                                Şu zamanda
                            </label>
                            {form.data.when === 'later' && (
                                <input
                                    type="datetime-local"
                                    aria-label="Gönderim tarihi ve saati (Türkiye saati)"
                                    aria-invalid={errors.scheduled_at ? true : undefined}
                                    aria-describedby={errors.scheduled_at ? 'scheduled-at-error' : undefined}
                                    value={form.data.scheduled_at}
                                    onChange={(e) => form.setData('scheduled_at', e.target.value)}
                                    className={`${inputClass} w-auto`}
                                />
                            )}
                        </fieldset>
                        <FieldError id="scheduled-at-error" message={errors.scheduled_at} />
                        <Button
                            type="submit"
                            variant="success"
                            icon={CalendarCheck}
                            loading={form.processing}
                            disabled={blocked}
                            className="w-full sm:w-auto"
                        >
                            {scheduled ? 'Zamanı değiştir' : 'Onayla ve planla'}
                        </Button>
                    </form>
                )}
            </div>

            <FormAlert messages={[errors.schedule, errors.when]} />

            <div className="flex flex-wrap gap-2 border-t border-line pt-4">
                {scheduled && !campaign.sending_started && (
                    <Button
                        variant="secondary"
                        size="sm"
                        icon={Undo2}
                        onClick={revert}
                        loading={busy === 'revert'}
                        disabled={busy !== null}
                    >
                        Taslağa geri al
                    </Button>
                )}
                <Button
                    variant="danger-ghost"
                    size="sm"
                    icon={Ban}
                    onClick={() => setConfirmCancel(true)}
                    disabled={busy !== null}
                >
                    Kampanyayı iptal et
                </Button>
            </div>

            <ConfirmDialog
                open={confirmCancel}
                title="Kampanya iptal edilsin mi?"
                confirmLabel="İptal et"
                cancelLabel="Vazgeç"
                loading={busy === 'cancel'}
                onConfirm={cancel}
                onCancel={() => setConfirmCancel(false)}
            >
                {campaign.sending_started
                    ? 'Kuyrukta bekleyen mesajlar gönderilmez; gönderilmiş olanlar geri alınamaz.'
                    : 'Kampanya iptal edilir ve bir daha planlanamaz. Bu geri alınamaz.'}
            </ConfirmDialog>
        </section>
    );
}
