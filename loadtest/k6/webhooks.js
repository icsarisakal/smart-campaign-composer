// Webhook load test: signed provider events at a growing rate against
// /api/webhooks/{channel}. Most events are new (opened, clicked, converted) for
// messages a load-test campaign sent; some repeat an event already recorded, and
// some name a message the application does not know, which must answer 404.
//
//   make load-send                # sends a campaign and exports its provider IDs
//   make k6-webhooks RATE=300     # events per second at the plateau
import { check } from 'k6';
import crypto from 'k6/crypto';
import { SharedArray } from 'k6/data';
import http from 'k6/http';

const ids = new SharedArray('provider ids', () => JSON.parse(open('/data/provider-ids.json')));
const secret = __ENV.WEBHOOK_SECRET;
const base = __ENV.BASE_URL || 'http://app:8000';
const rate = Number(__ENV.RATE || 300);

export const options = {
    scenarios: {
        webhooks: {
            executor: 'ramping-arrival-rate',
            startRate: 20,
            timeUnit: '1s',
            preAllocatedVUs: 50,
            maxVUs: 500,
            stages: [
                { target: rate, duration: '30s' },
                { target: rate, duration: '1m' },
                { target: 0, duration: '10s' },
            ],
        },
    },
    thresholds: {
        'http_req_duration{kind:new}': ['p(95)<300'],
        'http_req_duration{kind:duplicate}': ['p(95)<300'],
        checks: ['rate>0.99'],
    },
};

export function setup() {
    if (!secret) {
        throw new Error('WEBHOOK_SECRET is not set');
    }
    if (ids.length === 0) {
        throw new Error('No provider IDs; run make load-send first');
    }
}

function eventFor(channel) {
    const events = channel === 'email' ? ['opened', 'clicked', 'converted'] : ['clicked', 'converted'];
    return events[Math.floor(Math.random() * events.length)];
}

export default function () {
    const target = ids[Math.floor(Math.random() * ids.length)];
    const event = eventFor(target.channel);
    const roll = Math.random();

    let kind = 'new';
    let messageID = target.id;
    let eventID = `${target.id}:k6:${__VU}:${__ITER}`;
    if (roll < 0.1) {
        // The same event for the same message: recorded once, then a duplicate.
        kind = 'duplicate';
        eventID = `${target.id}:k6:${event}`;
    } else if (roll < 0.15) {
        kind = 'unknown';
        messageID = `k6-unknown-${__VU}-${__ITER}`;
        eventID = messageID;
    }

    const body = JSON.stringify({
        provider_event_id: eventID,
        provider_message_id: messageID,
        event,
        occurred_at: new Date().toISOString(),
        data: event === 'converted' ? { amount: 199.9, currency: 'TRY' } : {},
    });
    const res = http.post(`${base}/api/webhooks/${target.channel}`, body, {
        headers: { 'Content-Type': 'application/json', 'X-Signature': crypto.hmac('sha256', secret, body, 'hex') },
        tags: { kind, name: 'POST /api/webhooks/{channel}' },
        responseCallback: http.expectedStatuses(200, 404),
    });

    check(res, {
        'answered as expected': (r) => (kind === 'unknown' ? r.status === 404 : r.status === 200),
    });
}
