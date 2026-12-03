import type { Channel, Preview } from '../SegmentPreview';

export type Approval = 'pending' | 'approved' | 'rejected';
export type Part = 'plan' | 'segment' | 'sms' | 'email.A' | 'email.B';
export type Status = 'draft' | 'scheduled' | 'sent' | 'cancelled';
export type Stage =
    | 'generating'
    | 'clarifying'
    | 'review'
    | 'scheduled'
    | 'ready_to_send'
    | 'sending'
    | 'sent'
    | 'summarizing'
    | 'failed'
    | 'cancelled';

export interface Campaign {
    id: number;
    name: string;
    brief: string;
    status: Status;
    stage: Stage;
    scheduled_at: string | null;
    sending_started: boolean;
    last_error: string | null;
    plan_approval: Approval;
    plan_version: number;
    segment_approval: Approval;
    segment_stale: boolean;
    can_retry: boolean;
}

export interface Plan {
    name: string;
    objective: string;
    channels: Channel[];
    audience_description: string;
    key_message: string;
    tone: string;
    offer: string | null;
    timing_hint: string | null;
    ab_test: boolean;
    language: 'tr' | 'en';
    constraints: string[] | null;
}

export interface Question {
    id: string;
    question: string;
    reason: string;
}

export interface EmailBlocks {
    subject: string;
    preheader: string;
    headline: string;
    paragraphs: string[];
    cta: { label: string; url: string };
}

export interface SmsInfo {
    body_text: string;
    message: string;
    info: { encoding: 'gsm7' | 'ucs2'; characters: number; parts: number; non_gsm?: string[] };
}

export interface Content {
    id: number;
    part: Part;
    approval: Approval;
    stale: boolean;
    version: number;
    sms?: SmsInfo;
    email?: EmailBlocks;
    html?: string;
}

export interface Call {
    id: number;
    step: string;
    prompt_version: string;
    model: string;
    attempt: number;
    status: 'succeeded' | 'invalid' | 'failed';
    cost_usd: string;
    latency_ms: number | null;
    created_at: string;
}

export interface SegmentView {
    definition: string;
    preview: Preview | null;
}

export const partLabels: Record<Part, string> = {
    plan: 'Plan',
    segment: 'Segment',
    sms: 'SMS',
    'email.A': 'E-posta A',
    'email.B': 'E-posta B',
};

export const stageLabels: Record<Stage, string> = {
    generating: 'Claude yazıyor',
    clarifying: 'Cevap bekliyor',
    review: 'Onay bekliyor',
    scheduled: 'Planlandı',
    ready_to_send: 'Gönderime hazır',
    sending: 'Gönderiliyor',
    sent: 'Gönderildi',
    summarizing: 'Özetleniyor',
    failed: 'Hata',
    cancelled: 'İptal',
};

export interface Rates {
    delivery: number;
    open: number | null;
    click: number;
    conversion: number;
    unsubscribe: number;
}

export interface Funnel {
    channel?: Channel;
    variant?: 'A' | 'B';
    messages: number;
    sent: number;
    delivered: number;
    failed: number;
    skipped: number;
    opened: number;
    clicked: number;
    converted: number;
    unsubscribed: number;
    revenue: number;
    rates: Rates;
}

export interface Comparison {
    a: number;
    b: number;
    p_value: number;
    significant: boolean;
    winner: 'A' | 'B' | null;
}

export interface ABTest {
    delivered_a: number;
    delivered_b: number;
    click: Comparison;
    conversion: Comparison;
    enough: boolean;
}

export interface TimelinePoint {
    at: string;
    delivered: number;
    opened: number;
    clicked: number;
    converted: number;
    revenue: number;
}

export interface Recommendation {
    title: string;
    detail: string;
    area: 'audience' | 'content' | 'timing' | 'channel' | 'offer' | 'ab_test';
}

export interface Insight {
    id: number;
    summary: string;
    highlights: string[];
    recommendations: Recommendation[];
    source: 'window' | 'manual';
    created_at: string;
}

export interface Results {
    report: { funnels: Funnel[]; channels: Funnel[]; total: Funnel; ab_test: ABTest | null };
    timeline: { bucket_seconds: number; points: TimelinePoint[] };
    insights: Insight[];
    window_ends_at: string;
}

export interface ChannelDelivery {
    channel: Channel;
    total: number;
    queued: number;
    sent: number;
    delivered: number;
    failed: number;
    skipped: number;
    opened: number;
    clicked: number;
    converted: number;
    unsubscribed: number;
}
