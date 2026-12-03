import { useForm } from '@inertiajs/react';
import { useState } from 'react';

import { channelLabels, type Channel } from '../SegmentPreview';
import PartCard from './PartCard';
import type { Campaign, Plan } from './types';

const input = 'w-full rounded-md border border-stone-300 px-3 py-2 text-sm';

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

    return (
        <PartCard
            campaignId={campaign.id}
            part="plan"
            title="Plan"
            approval={campaign.plan_approval}
            version={campaign.plan_version}
            editable={editable}
            onEdit={() => setEditing(!editing)}
        >
            {editing ? (
                <form onSubmit={save} className="grid gap-3 text-sm">
                    <label className="grid gap-1">
                        Ad
                        <input
                            className={input}
                            value={form.data.name}
                            onChange={(e) => form.setData('name', e.target.value)}
                        />
                    </label>
                    <label className="grid gap-1">
                        Amaç
                        <textarea
                            className={input}
                            rows={2}
                            value={form.data.objective}
                            onChange={(e) => form.setData('objective', e.target.value)}
                        />
                    </label>
                    <div className="flex items-center gap-4">
                        Kanallar
                        {(['sms', 'email'] as Channel[]).map((channel) => (
                            <label key={channel} className="flex items-center gap-1">
                                <input
                                    type="checkbox"
                                    checked={form.data.channels.includes(channel)}
                                    onChange={() => toggleChannel(channel)}
                                />
                                {channelLabels[channel]}
                            </label>
                        ))}
                        <label className="flex items-center gap-1">
                            <input
                                type="checkbox"
                                checked={form.data.ab_test}
                                onChange={(e) => form.setData('ab_test', e.target.checked)}
                            />
                            E-postada A/B testi
                        </label>
                    </div>
                    <label className="grid gap-1">
                        Hedef kitle
                        <textarea
                            className={input}
                            rows={2}
                            value={form.data.audience_description}
                            onChange={(e) => form.setData('audience_description', e.target.value)}
                        />
                    </label>
                    <label className="grid gap-1">
                        Ana mesaj
                        <textarea
                            className={input}
                            rows={2}
                            value={form.data.key_message}
                            onChange={(e) => form.setData('key_message', e.target.value)}
                        />
                    </label>
                    <div className="grid gap-3 sm:grid-cols-3">
                        <label className="grid gap-1">
                            Ton
                            <input
                                className={input}
                                value={form.data.tone}
                                onChange={(e) => form.setData('tone', e.target.value)}
                            />
                        </label>
                        <label className="grid gap-1">
                            Teklif
                            <input
                                className={input}
                                value={form.data.offer}
                                onChange={(e) => form.setData('offer', e.target.value)}
                            />
                        </label>
                        <label className="grid gap-1">
                            Zamanlama
                            <input
                                className={input}
                                value={form.data.timing_hint}
                                onChange={(e) => form.setData('timing_hint', e.target.value)}
                            />
                        </label>
                    </div>
                    <label className="grid gap-1">
                        Kısıtlar (her satıra bir tane)
                        <textarea
                            className={input}
                            rows={3}
                            value={form.data.constraints}
                            onChange={(e) => form.setData('constraints', e.target.value)}
                        />
                    </label>
                    {Object.values(form.errors).map((error) => (
                        <p key={error} className="whitespace-pre-line text-red-600">
                            {error}
                        </p>
                    ))}
                    <div>
                        <button
                            type="submit"
                            disabled={form.processing}
                            className="rounded-md bg-stone-900 px-4 py-2 text-white hover:bg-stone-700"
                        >
                            Kaydet
                        </button>
                    </div>
                </form>
            ) : (
                <dl className="grid gap-3 text-sm sm:grid-cols-2">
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
        <div className={wide ? 'sm:col-span-2' : ''}>
            <dt className="text-xs text-stone-500">{label}</dt>
            <dd>{value}</dd>
        </div>
    );
}
