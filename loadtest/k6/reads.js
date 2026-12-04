// Read load test: marketers opening the dashboard and a campaign's results page,
// and trying segments on the Segment Lab, at the same time. Run it alone, or while
// make load-send is sending to see reads and sending compete for the database.
//
//   make k6-reads CAMPAIGN_ID=2 VUS=20 LOAD_EMAIL=… LOAD_PASSWORD=…
//
// The pages need a signed-in user: each virtual user signs in once with LOAD_EMAIL and
// LOAD_PASSWORD (a user with the dashboard, campaign and Segment Lab permissions and
// without two-factor authentication), then keeps its session cookie.
import { check, fail, sleep } from 'k6';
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
    // k6 empties each virtual user's cookie jar between iterations; keep it, so the
    // session cookie of the one sign-in lasts the whole run.
    noCookiesReset: true,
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

let signedIn = false;

function xsrf() {
    const jar = http.cookieJar();
    let token = jar.cookiesForURL(base)['XSRF-TOKEN'];
    if (!token) {
        http.get(`${base}/login`, { headers: inertia, tags: { name: 'GET /login' } });
        token = jar.cookiesForURL(base)['XSRF-TOKEN'];
    }
    return decodeURIComponent(token[0]);
}

function signIn() {
    if (signedIn) {
        return;
    }
    const res = http.post(`${base}/login`, JSON.stringify({ email: __ENV.LOAD_EMAIL, password: __ENV.LOAD_PASSWORD }), {
        headers: { ...inertia, 'Content-Type': 'application/json', 'X-XSRF-TOKEN': xsrf() },
        tags: { name: 'POST /login' },
    });
    if (res.status !== 200 || res.url.endsWith('/login')) {
        fail('sign-in failed: set LOAD_EMAIL and LOAD_PASSWORD to a user without two-factor authentication');
    }
    signedIn = true;
}

function page(path, name, component) {
    signIn();
    const res = http.get(`${base}${path}`, { headers: inertia, tags: { name } });
    // The component name tells a page from the login page a lost session would redirect to.
    check(res, { 'page loaded': (r) => r.status === 200 && r.json('component') === component });
    sleep(1);
}

export function dashboard() {
    const days = [7, 30, 90][__ITER % 3];
    page(`/dashboard?days=${days}`, 'GET /dashboard', 'Dashboard/Index');
}

export function campaign() {
    page(`/campaigns/${campaignID}`, 'GET /campaigns/{id}', 'Campaigns/Show');
}

const cities = ['İstanbul', 'Ankara', 'İzmir', 'Bursa', 'Antalya'];

// segments previews a definition the way the Segment Lab does: a CSRF-protected
// form post that redirects back to the lab with the preview.
export function segments() {
    signIn();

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
            'X-XSRF-TOKEN': xsrf(),
            Referer: `${base}/segments/lab`,
        },
        tags: { name: 'POST /segments/lab/previews' },
    });
    check(res, { 'preview shown': (r) => r.status === 200 && r.json('component') === 'Segments/Lab' });
    sleep(2);
}
