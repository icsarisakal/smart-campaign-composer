// Takes the screenshots in this folder from the running dev stack (make dev), inside a
// Playwright container on the compose network, so nothing is installed on the host:
//
//   docker run --rm --network smart-campaign-composer_default \
//     -v "$PWD/evidence/claude-api:/out" -w /out mcr.microsoft.com/playwright:v1.65.1-noble \
//     sh -c 'npm i --no-save --silent playwright@1.65.1 && node capture.mjs'
//
// The pages link to 127.0.0.1:8000 and to Vite on localhost:5173, as on the host, so the
// script forwards those ports to the compose services before it opens the browser.
// Pass LOGIN_EMAIL and LOGIN_PASSWORD when the app asks for a login.
import net from 'node:net';
import { chromium } from 'playwright';

const forwards = { 8000: 'app', 5173: 'vite', 3000: 'grafana' };
for (const [port, host] of Object.entries(forwards)) {
    net.createServer((client) => {
        const upstream = net.connect(Number(port), host);
        client.pipe(upstream).pipe(client);
        upstream.on('error', () => client.destroy());
        client.on('error', () => upstream.destroy());
    }).listen(Number(port), '::');
}

const app = 'http://127.0.0.1:8000';
// The day the real Claude calls were made (UTC), for the Grafana time range.
const from = Date.parse('2026-12-03T16:00:00Z');
const to = Date.parse('2026-12-03T22:30:00Z');

const shots = [
    { file: '01-ai-settings-usage.png', url: `${app}/settings/ai` },
    { file: '02-campaign-2-ai-calls.png', url: `${app}/campaigns/2`, open: 'AI çağrıları' },
    { file: '03-campaign-3-ai-calls.png', url: `${app}/campaigns/3`, open: 'AI çağrıları' },
    { file: '04-audit-claude.png', url: `${app}/audit` },
    // The Claude metrics were added after these calls, so the log panel (Loki) is the record.
    {
        file: '05-grafana-claude-call-logs.png',
        url: `http://127.0.0.1:3000/d/scc-claude/claude?orgId=1&from=${from}&to=${to}&viewPanel=panel-9&kiosk`,
        wait: 15000,
    },
];

const browser = await chromium.launch();
const page = await browser.newPage({ viewport: { width: 1440, height: 1000 }, locale: 'tr-TR' });

if (process.env.LOGIN_EMAIL) {
    await page.goto(`${app}/login`, { waitUntil: 'networkidle' });
    await page.fill('input[name=email]', process.env.LOGIN_EMAIL);
    await page.fill('input[name=password]', process.env.LOGIN_PASSWORD ?? '');
    await Promise.all([page.waitForURL((url) => !url.pathname.startsWith('/login')), page.press('input[name=password]', 'Enter')]);
}

for (const shot of shots.filter((s) => !process.env.ONLY || s.file.startsWith(process.env.ONLY))) {
    await page.goto(shot.url, { waitUntil: 'networkidle' });
    if (shot.open) {
        await page.locator('summary', { hasText: shot.open }).click();
    }
    await page.waitForTimeout(shot.wait ?? 1000);
    await page.screenshot({ path: shot.file, fullPage: true });
    console.log('saved', shot.file);
}

await browser.close();
process.exit(0);
