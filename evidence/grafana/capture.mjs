// Takes a screenshot of each provisioned Grafana dashboard for the last RANGE (default
// 30m), from a Playwright container on the compose network:
//
//   docker run --rm --network smart-campaign-composer_default \
//     -v "$PWD/evidence/grafana:/out" -w /out mcr.microsoft.com/playwright:v1.65.1-noble \
//     sh -c 'npm i --no-save --silent playwright@1.65.1 && node capture.mjs'
import net from 'node:net';
import { chromium } from 'playwright';

net.createServer((client) => {
    const upstream = net.connect(3000, 'grafana');
    client.pipe(upstream).pipe(client);
    upstream.on('error', () => client.destroy());
    client.on('error', () => upstream.destroy());
}).listen(3000, '::');

const range = process.env.RANGE ?? '30m';
const dashboards = [
    { file: '01-genel-bakis.png', uid: 'scc-overview', height: 2300 },
    { file: '02-gonderim.png', uid: 'scc-sending', height: 1900 },
    { file: '03-claude.png', uid: 'scc-claude', height: 1500 },
    { file: '04-uygulama.png', uid: 'scc-app', height: 1300 },
    { file: '05-yuk-testi.png', uid: 'scc-loadtest', height: 1300 },
];

const browser = await chromium.launch();
for (const d of dashboards) {
    const page = await browser.newPage({ viewport: { width: 1600, height: d.height } });
    await page.goto(`http://127.0.0.1:3000/d/${d.uid}?orgId=1&from=now-${range}&to=now&refresh=`, {
        waitUntil: 'networkidle',
    });
    await page.waitForTimeout(10000);
    await page.screenshot({ path: d.file, fullPage: true });
    console.log('saved', d.file, await page.title());
    await page.close();
}
await browser.close();
process.exit(0);
