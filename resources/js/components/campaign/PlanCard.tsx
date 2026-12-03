import { useForm } from '@inertiajs/react';
import { useState } from 'react';

import { channelLabels, type Channel } from '../SegmentPreview';
import Button from '../ui/Button';
import Field, { FieldError, FormAlert, inputClass } from '../ui/Field';
import PartCard from './PartCard';
import type { Campaign, Plan } from './types';

const fieldKeys = [
    'name',
    'objective',
    'channels',
    'audience_description',
    'key_message',
    'tone',
    'offer',
    'timing_hint',
];

export default function PlanCard({ campaign, plan, editable }: { campaign: Campaign; plan: Plan; editable: boolean }) {
    const [editing, setEditing] = useState(false);
    const form = useForm({
        name: plan.name,
        objective: plan.objective,
        channels: plan.channels,
        audience_description: plan.audience_description,
        key_message: plan.key_message,
        tone: plan.tone,
        offer: plan.offer ?? '',
        timing_hint: plan.timing_hint ?? '',
        ab_test: plan.ab_test,
        language: plan.language,
        constraints: (plan.constraints ?? []).join('\n'),
    });
    const errors = form.errors as Record<string, string | undefined>;

    function save(event: React.FormEvent) {
        event.preventDefault();
        form.transform((data) => ({
            ...data,
            constraints: data.constraints.split('\n').filter((line) => line.trim() !== ''),
        }));
        form.put(`/campaigns/${campaign.id}/plan`, { preserveScroll: true, onSuccess: () => setEditing(false) });
    }

    function toggleChannel(channel: Channel) {
        const channels = form.data.channels.includes(channel)
            ? form.data.channels.filter((c) => c !== channel)
            : [...form.data.channels, channel];
        form.setData('channels', channels);
    }

    const constraintErrors = Object.entries(errors)
        .filter(([key]) => key.startsWith('constraints'))
        .map(([, message]) => message);
    const otherErrors = Object.entries(errors)
        .filter(([key]) => !fieldKeys.includes(key) && !key.startsWith('constraints'))
        .map(([, message]) => message);

    return (
        <PartCard
            campaignId={campaign.id}
            part="plan"
            title="Plan"
            approval={campaign.plan_approval}
            version={campaign.plan_version}
            editable={editable}
            editing={editing}
            onEdit={() => setEditing(!editing)}
        >
            {editing ? (
                <form onSubmit={save} className="grid gap-4">
                    <FormAlert messages={otherErrors} />
                    <Field id="plan-name" label="Ad" error={errors.name} required>
                        <input
                            className={inputClass}
                            value={form.data.name}
                            onChange={(e) => form.setData('name', e.target.value)}
                        />
                    </Field>
                    <Field id="plan-objective" label="Amaç" error={errors.objective} required>
                        <textarea
                            className={inputClass}
                            rows={2}
                            value={form.data.objective}
                            onChange={(e) => form.setData('objective', e.target.value)}
                        />
                    </Field>
                    <fieldset className="flex flex-col gap-1.5">
                        <legend className="mb-1.5 text-sm font-medium">
                            Kanallar
                            <span aria-hidden className="ml-0.5 text-danger">
                                *
                            </span>
                        </legend>
                        <div className="flex flex-wrap items-center gap-x-5 gap-y-2 text-sm">
                            {(['sms', 'email'] as Channel[]).map((channel) => (
                                <label key={channel} className="flex items-center gap-2">
                                    <input
                                        type="checkbox"
                                        checked={form.data.channels.includes(channel)}
                                        onChange={() => toggleChannel(channel)}
                                        className="size-4"
                                    />
                                    {channelLabels[channel]}
                                </label>
                            ))}
                            <label className="flex items-center gap-2">
                                <input
                                    type="checkbox"
                                    checked={form.data.ab_test}
                                    onChange={(e) => form.setData('ab_test', e.target.checked)}
                                    className="size-4"
                                />
                                E-postada A/B testi
                            </label>
                        </div>
                        <FieldError message={errors.channels} />
                    </fieldset>
                    <Field id="plan-audience" label="Hedef kitle" error={errors.audience_description} required>
                        <textarea
                            className={inputClass}
                            rows={2}
                            value={form.data.audience_description}
                            onChange={(e) => form.setData('audience_description', e.target.value)}
                        />
                    </Field>
                    <Field id="plan-message" label="Ana mesaj" error={errors.key_message} required>
                        <textarea
                            className={inputClass}
                            rows={2}
                            value={form.data.key_message}
                            onChange={(e) => form.setData('key_message', e.target.value)}
                        />
                    </Field>
                    <div className="grid gap-4 sm:grid-cols-3">
                        <Field id="plan-tone" label="Ton" error={errors.tone} required>
                            <input
                                className={inputClass}
                                value={form.data.tone}
                                onChange={(e) => form.setData('tone', e.target.value)}
                            />
                        </Field>
                        <Field id="plan-offer" label="Teklif" error={errors.offer}>
                            <input
                                className={inputClass}
                                value={form.data.offer}
                                onChange={(e) => form.setData('offer', e.target.value)}
                            />
                        </Field>
                        <Field id="plan-timing" label="Zamanlama" error={errors.timing_hint}>
                            <input
                                className={inputClass}
                                value={form.data.timing_hint}
                                onChange={(e) => form.setData('timing_hint', e.target.value)}
                            />
                        </Field>
                    </div>
                    <Field
                        id="plan-constraints"
                        label="Kısıtlar"
                        hint="Her satıra bir kısıt."
                        error={constraintErrors.join('\n') || undefined}
                    >
                        <textarea
                            className={inputClass}
                            rows={3}
                            value={form.data.constraints}
                            onChange={(e) => form.setData('constraints', e.target.value)}
                        />
                    </Field>
                    <div className="flex gap-2">
                        <Button type="submit" loading={form.processing}>
                            Kaydet
                        </Button>
                        <Button variant="ghost" onClick={() => setEditing(false)} disabled={form.processing}>
                            Vazgeç
                        </Button>
                    </div>
                </form>
            ) : (
                <dl className="grid gap-x-6 gap-y-4 text-sm sm:grid-cols-2">
                    <Item label="Amaç" value={plan.objective} />
                    <Item
                        label="Kanallar"
                        value={`${plan.channels.map((c) => channelLabels[c]).join(' + ')}${plan.ab_test ? ' · e-postada A/B' : ''}`}
                    />
                    <Item label="Hedef kitle" value={plan.audience_description} wide />
                    <Item label="Ana mesaj" value={plan.key_message} wide />
                    <Item label="Ton" value={plan.tone} />
                    <Item label="Teklif" value={plan.offer ?? '–'} />
                    <Item label="Zamanlama" value={plan.timing_hint ?? '–'} />
                    {plan.constraints && plan.constraints.length > 0 && (
                        <Item label="Kısıtlar" value={plan.constraints.join(' · ')} wide />
                    )}
                </dl>
            )}
        </PartCard>
    );
}

function Item({ label, value, wide }: { label: string; value: string; wide?: boolean }) {
    return (
        <div className={`flex flex-col gap-0.5 ${wide ? 'sm:col-span-2' : ''}`}>
            <dt className="text-xs font-medium text-ink-subtle">{label}</dt>
            <dd className="leading-relaxed">{value}</dd>
        </div>
    );
}
