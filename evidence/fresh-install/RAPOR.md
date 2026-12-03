# Temiz kurulum: uçtan uca doğrulama

Bu rapor, teslim şartlarının temiz bir kopyada çalıştığını gösterir:

- `docker compose up` ile tek komutla kurulum (seed ve mock sağlayıcı dahil).
- `.env` ve API anahtarı olmadan çalışan `make test`.
- Frontend ile backend arasındaki akışın bütünlüklü çalışması.

Deneme 4 Aralık 2026'da yapıldı.

## Ortam

- **Temiz kopya:** Reponun commit'lenecek dosyaları (`git ls-files -co --exclude-standard`) `.tmp/fresh/` altına kopyalandı.
  - `.env`, `node_modules` ve derlenmiş çıktılar kopyada yoktu.
  - Geliştirme ortamının veritabanına dokunmamak için compose projesi ayrı bir adla (`-p scc-fresh`) ve boş volume'larla çalıştı.
- **Host:** Yalnızca Docker. Go, Node ve PHP kullanılmadı.
- **Claude:** API anahtarı yok, yani mock Claude çalıştı.

## 1. `docker compose up`

```sh
docker compose -p scc-fresh up -d --build
```

| Kontrol | Sonuç |
|---|---|
| Compose `.env` olmadan başladı | Evet |
| `migrate` | `15 migrations ran.` → `customers 7.20s` → `Database seeded.` (20.000 müşteri) |
| `APP_KEY`, `WEBHOOK_SECRET` | Entrypoint üretti; mock sağlayıcının imzalı webhook'ları kabul edildi (sonuçlarda iletim > 0) |
| `GET /` | `302 → /login → /setup` (henüz kullanıcı yok) |

## 2. `make test`

```sh
cd .tmp/fresh && COMPOSE_PROJECT_NAME=scc-fresh make test
```

Sonuç: `EXIT=0`.

- Go paketlerinin hepsi `ok`: `analytics`, `content`, `delivery`, `llm`, `planning`, `segment`, `sending`, `sms`, `tests/feature`, `theme`, `totp`.
- `vp check`: `All 77 files are correctly formatted`, `Found no warnings, lint errors, or type errors in 54 files`.

## 3. Tarayıcıda uçtan uca akış

[`e2e.mjs`](e2e.mjs) compose ağında bir Playwright konteynerinde çalıştı ve 15 adımın hepsi geçti (`All steps passed.`). Her adımda bir ekran görüntüsü alındı:

| # | Adım | Doğrulanan |
|---|---|---|
| 01 | İlk ziyaret | Kullanıcı yokken ilk kurulum sayfası açılır |
| 02 | Yönetici oluşturuldu | Dashboard; üstte "Mock Claude modu" uyarısı |
| 03 | Brief → onay ekranı | Mock Claude plan, segment, SMS ve A/B e-postalarını yazdı; beş parça onay bekliyor |
| 04 | Onay → planla → gönderim | Kampanya gönderildi. Mock sağlayıcının imzalı webhook'larıyla iletim, açılma ve tık sayıları geldi; huni, A/B kartı ve grafikler görünüyor. |
| 05–06 | Yönetici kullanıcı ekledi | Kişi bazlı yetkiler (Dashboard, Kampanyaları görme, Kampanya onaylama); listede "Geçici şifre" durumu |
| 07 | Denetim kaydı | Kullanıcı değişiklikleri, yapan kişinin adıyla |
| 08 | Mailpit | Geçici şifre e-postası (bu throwaway kurulumdaki demo kullanıcıya ait) |
| 09 | Geçici şifreyle giriş | Başka hiçbir sayfa açılmaz; Hesabım'da şifre değiştirme istenir |
| 10 | Şifre değişti | Menüde yalnızca yetkili bölümler var (Dashboard, Kampanyalar); "Yeni kampanya" butonu yok |
| 11 | Yetkisiz sayfa | `/settings/ai` sunucudan **403** döner |
| 12–13 | 2FA açma | QR ve anahtar; kod doğrulanınca 8 kurtarma kodu bir kez gösterildi |
| 14 | Çıkış → giriş | Şifreden sonra kod istenir; az önce kullanılan kod **reddedilir** (replay koruması) |
| 15 | Yeni kodla giriş | Giriş tamamlandı |

Görüntülerdeki şifre, 2FA anahtarı ve kurtarma kodları, deneme bitince volume'larıyla silinen bir kurulumdaki demo kullanıcılara aittir.

## Denemenin bulduğu hatalar

Bu deneme iki hata buldu ve ikisi de aynı denemeyle doğrulanarak düzeltildi:

1. **Kampanya sayfası production build'de boş açılıyordu.** Sayfa yetki hook'unu, ability'yi sağlayan layout'tan önce çağırıyordu ve `@casl/react` 7 bu durumda hata veriyor. Ability artık sayfanın kendi prop'larından kuruluyor.
2. **`docker compose up` ile webhook'lar 400 alıyordu.** `APP_ENV` verilmediği için uygulama production modunda çalışıyor ve yalnızca `APP_URL` host'una cevap veriyor (`TrustHosts`). Mock sağlayıcının webhook'ları ve Prometheus `app:8000`'e geldiği için 400 alıyordu; iletim sayıları 0'da kalıyordu. `TRUSTED_HOSTS=app` eklendi (ADR-0013).

## Yeniden çalıştırmak

Temiz bir kopyada:

```sh
docker compose up -d --build
docker run --rm --network smart-campaign-composer_default \
  -v "$PWD/evidence/fresh-install:/out" -w /out mcr.microsoft.com/playwright:v1.65.1-noble \
  sh -c 'npm i --no-save --silent playwright@1.65.1 && node e2e.mjs'
```

Script veritabanında hiç kullanıcı olmadığını varsayar, çünkü ilk adımı setup'tır.
