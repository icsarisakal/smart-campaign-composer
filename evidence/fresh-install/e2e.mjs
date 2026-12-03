// End-to-end check of a fresh install, in a real browser, without an API key: first-run
// setup, a campaign from brief to sent with the mock Claude and the mock providers, a new
// user with a temporary password from Mailpit, the forced password change, per-user
// permissions and two-factor sign-in. It saves a screenshot at each step.
//
// Run it against a stack started with `docker compose up` on a clean clone, from a
// Playwright container on the stack's network (nothing is installed on the host):
//
//   docker run --rm --network <project>_default -v "$PWD/evidence/fresh-install:/out" -w /out \
//     mcr.microsoft.com/playwright:v1.65.1-noble \
//     sh -c 'npm i --no-save --silent playwright@1.65.1 && node e2e.mjs'
import crypto from 'node:crypto';
import net from 'node:net';
import { chromium } from 'playwright';

// The app links to 127.0.0.1:8000 as on the host; forward it, and Mailpit, to the services.
for (const [port, host] of Object.entries({ 8000: 'app', 8025: 'mailpit' })) {
    net.createServer((client) => {
        const upstream = net.connect(Number(port), host);
        client.pipe(upstream).pipe(client);
        upstream.on('error', () => client.destroy());
        client.on('error', () => upstream.destroy());
    }).listen(Number(port), '::');
}

const app = 'http://127.0.0.1:8000';
const mailpit = 'http://127.0.0.1:8025';
const admin = { name: 'Demo Yönetici', email: 'admin@example.com', password: 'demo-yonetici-2026' };
const marketer = { name: 'Demo Pazarlamacı', email: 'pazarlamaci@example.com', password: 'demo-pazarlamaci-2026' };
const brief = "İstanbul'daki müşterilere bu hafta sonuna özel %20 indirim; SMS ve e-posta, e-postada A/B testi.";

const browser = await chromium.launch();
const page = await browser.newPage({ viewport: { width: 1440, height: 1000 }, locale: 'tr-TR' });
let shot = 0;
async function snap(name) {
    shot += 1;
    const file = `${String(shot).padStart(2, '0')}-${name}.png`;
    await page.waitForTimeout(400);
    await page.screenshot({ path: file, fullPage: true });
    console.log('saved', file, page.url());
}
function step(text) {
    console.log(`\n== ${text}`);
}
const button = (name) => page.getByRole('button', { name, exact: true });
// A required field's label ends with an asterisk.
const field = (label) => page.getByLabel(new RegExp(`^${label.replace(/[()]/g, '\\$&')}\\s*\\*?$`));

step('First visit: no users yet, so setup');
await page.goto(app, { waitUntil: 'networkidle' });
if (!page.url().endsWith('/setup')) throw new Error(`expected /setup, got ${page.url()}`);
await snap('setup');
await field('Ad soyad').fill(admin.name);
await field('E-posta').fill(admin.email);
await field('Şifre').fill(admin.password);
await field('Şifre (tekrar)').fill(admin.password);
await Promise.all([page.waitForURL('**/dashboard'), button('Yönetici hesabını oluştur').click()]);
await snap('admin-dashboard-mock-banner');

step('A campaign from the brief, written by the mock Claude');
await page.goto(`${app}/campaigns/create`, { waitUntil: 'networkidle' });
await field('Kampanya isteği').fill(brief);
await Promise.all([page.waitForURL(/\/campaigns\/\d+$/), button('Claude ile hazırla').click()]);
// Plan, segment, SMS and the two e-mail variants: five parts to approve.
await page.waitForFunction(
    () => Array.from(document.querySelectorAll('button')).filter((b) => b.textContent.trim() === 'Onayla').length >= 5,
    null,
    { timeout: 120_000 },
);
await snap('campaign-review');

step('Approve every part, then schedule now');
// Each approval re-renders the page; wait until one button fewer is left.
for (let left = await button('Onayla').count(); left > 0; left = await button('Onayla').count()) {
    await button('Onayla').first().click();
    await page.waitForFunction(
        (n) =>
            Array.from(document.querySelectorAll('button')).filter((b) => b.textContent.trim() === 'Onayla').length < n,
        left,
        { timeout: 30_000 },
    );
}
await Promise.all([page.waitForRequest((r) => r.url().includes('/schedule')), button('Onayla ve planla').click()]);
await page.getByRole('heading', { name: 'Sonuçlar', exact: true }).waitFor({ timeout: 300_000 });
// Deliveries, opens and clicks arrive as signed webhooks from the mock provider.
await page.getByText(/[1-9][\d.]* iletildi/).waitFor({ timeout: 300_000 });
await page.waitForTimeout(5_000);
await snap('campaign-sent-results');

step('The admin adds a marketer who may view and approve campaigns');
await page.goto(`${app}/users/create`, { waitUntil: 'networkidle' });
await field('Ad soyad').fill(marketer.name);
await field('E-posta').fill(marketer.email);
for (const permission of ['Dashboard', 'Kampanyaları görme', 'Kampanya onaylama']) {
    await page.getByRole('checkbox', { name: permission }).check();
}
await snap('user-create');
await Promise.all([page.waitForURL('**/users'), button('Kullanıcıyı ekle ve şifreyi gönder').click()]);
await snap('users-list');
await page.goto(`${app}/audit?entity=user`, { waitUntil: 'networkidle' });
await snap('audit-user-changes');

step('The temporary password arrives in Mailpit');
const messages = await (await fetch(`${mailpit}/api/v1/messages`)).json();
const message = await (await fetch(`${mailpit}/api/v1/message/${messages.messages[0].ID}`)).json();
const temporary = message.Text.match(/Geçici şifre:\s*(\S+)/)[1];
await page.goto(`${mailpit}/view/${messages.messages[0].ID}`, { waitUntil: 'networkidle' });
await snap('mailpit-temporary-password');

step('The marketer signs in and must change the password first');
await page.goto(app, { waitUntil: 'networkidle' });
await Promise.all([page.waitForURL('**/login'), page.getByRole('button', { name: 'Çıkış yap' }).click()]);
await field('E-posta').fill(marketer.email);
await field('Şifre').fill(temporary);
await Promise.all([page.waitForURL('**/account'), button('Giriş yap').click()]);
await snap('must-change-password');
await field('Mevcut şifre').fill(temporary);
await field('Yeni şifre').fill(marketer.password);
await field('Yeni şifre (tekrar)').fill(marketer.password);
await Promise.all([page.waitForURL('**/dashboard'), button('Şifreyi değiştir').click()]);
await snap('marketer-limited-menu');

step('A part the marketer may not use is refused by the server');
const forbidden = await page.goto(`${app}/settings/ai`, { waitUntil: 'networkidle' });
if (forbidden.status() !== 403) throw new Error(`expected 403, got ${forbidden.status()}`);
await snap('forbidden-settings');

step('The marketer turns on two-factor authentication');
await page.goto(`${app}/account`, { waitUntil: 'networkidle' });
await button('İki adımlı doğrulamayı aç').click();
await page.locator('code').first().waitFor();
const secret = (await page.locator('code').first().textContent()).trim();
await snap('two-factor-setup');
const confirmedStep = Math.floor(Date.now() / 30_000);
await field('Doğrulama kodu').fill(totp(secret, confirmedStep));
await button('Onayla ve aç').click();
await page.getByText('Kurtarma kodlarınız. Bunlar').waitFor();
await snap('two-factor-recovery-codes');

step('Signing in again needs a new code; a used one is refused');
await Promise.all([page.waitForURL('**/login'), page.getByRole('button', { name: 'Çıkış yap' }).click()]);
await field('E-posta').fill(marketer.email);
await field('Şifre').fill(marketer.password);
await Promise.all([page.waitForURL('**/two-factor-challenge'), button('Giriş yap').click()]);
await field('Doğrulama kodu').fill(totp(secret, confirmedStep));
await button('Doğrula').click();
await page.getByText('Kod geçersiz ya da daha önce kullanıldı.').waitFor();
await snap('two-factor-replay-refused');
while (Math.floor(Date.now() / 30_000) <= confirmedStep) {
    await page.waitForTimeout(1_000);
}
await field('Doğrulama kodu').fill(totp(secret, Math.floor(Date.now() / 30_000)));
await Promise.all([page.waitForURL('**/dashboard'), button('Doğrula').click()]);
await snap('two-factor-signed-in');

console.log('\nAll steps passed.');
await browser.close();
process.exit(0);

// totp is RFC 6238 with SHA-1, 6 digits and 30-second steps, as the app checks it.
function totp(secret, counter) {
    const alphabet = 'ABCDEFGHIJKLMNOPQRSTUVWXYZ234567';
    let bits = '';
    for (const c of secret.replace(/=+$/, '')) bits += alphabet.indexOf(c).toString(2).padStart(5, '0');
    const key = Buffer.from(bits.match(/.{8}/g).map((b) => parseInt(b, 2)));
    const message = Buffer.alloc(8);
    message.writeBigUInt64BE(BigInt(counter));
    const mac = crypto.createHmac('sha1', key).update(message).digest();
    const offset = mac[mac.length - 1] & 15;
    return String((mac.readUInt32BE(offset) & 0x7fffffff) % 1_000_000).padStart(6, '0');
}
