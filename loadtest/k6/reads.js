// Read load test: marketers opening the dashboard and a campaign's results page,
// and trying segments on the Segment Lab, at the same time. Run it alone, or while
// make load-send is sending to see reads and sending compete for the database.
//
//   make k6-reads CAMPAIGN_ID=2 VUS=20
import { check, sleep } from 'k6';
import http from 'k6/http';

const base = __ENV.BASE_URL || 'http://app:8000';
const campaignID = __ENV.CAMPAIGN_ID || '1';
const vus = Number(__ENV.VUS || 20);
const inertia = {
    'X-Inertia': 'true',
    'X-Requested-With': 'XMLHttpRequest',
    Accept: 'text/html, application/xhtml+xml',
};

export const options = {
    scenarios: {
        dashboard: { executor: 'constant-vus', vus, duration: '1m', exec: 'dashboard' },
        campaign: { executor: 'constant-vus', vus, duration: '1m', exec: 'campaign' },
        segments: { executor: 'constant-vus', vus: Math.max(1, Math.floor(vus / 4)), duration: '1m', exec: 'segments' },
    },
    thresholds: {
        'http_req_duration{scenario:dashboard}': ['p(95)<1500'],
        'http_req_duration{scenario:campaign}': ['p(95)<2000'],
        'http_req_duration{scenario:segments}': ['p(95)<5000'],
        http_req_failed: ['rate<0.01'],
    },
};

function page(path, name) {
    const res = http.get(`${base}${path}`, { headers: inertia, tags: { name } });
    check(res, { 'page loaded': (r) => r.status === 200 && r.json('component') !== undefined });
    sleep(1);
}

export function dashboard() {
    const days = [7, 30, 90][__ITER % 3];
    page(`/dashboard?days=${days}`, 'GET /dashboard');
}

export function campaign() {
    page(`/campaigns/${campaignID}`, 'GET /campaigns/{id}');
}

const cities = ['İstanbul', 'Ankara', 'İzmir', 'Bursa', 'Antalya'];

// segments previews a definition the way the Segment Lab does: a CSRF-protected
// form post that redirects back to the lab with the preview.
export function segments() {
    const jar = http.cookieJar();
    let token = jar.cookiesForURL(base)['XSRF-TOKEN'];
    if (!token) {
        http.get(`${base}/segments/lab`, { headers: inertia, tags: { name: 'GET /segments/lab' } });
        token = jar.cookiesForURL(base)['XSRF-TOKEN'];
    }

    const definition = JSON.stringify({
        version: 1,
        channels: ['sms', 'email'],
        match: 'all',
        conditions: [{ field: 'city', operator: 'in', value: [cities[__ITER % cities.length]] }],
        events: [{ event_type: 'purchase', did: true, within_days: 90, min_count: 1, filters: [] }],
        exclude: { no_consent: true, freq_cap_days: 7 },
    });
    const res = http.post(`${base}/segments/lab/previews`, JSON.stringify({ definition }), {
        // The handler redirects back to the lab, as it does for the browser.
        headers: {
            ...inertia,
            'Content-Type': 'application/json',
            'X-XSRF-TOKEN': decodeURIComponent(token[0]),
            Referer: `${base}/segments/lab`,
        },
        tags: { name: 'POST /segments/lab/previews' },
    });
    check(res, { 'preview shown': (r) => r.status === 200 && r.json('component') === 'Segments/Lab' });
    sleep(2);
}
