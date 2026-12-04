# Smart Campaign Composer

Smart Campaign Composer, pazarlamacının doğal dille yazdığı kampanya isteğini Claude ile kampanya planına, hedef segmente ve SMS/e-posta içeriğine dönüştürür. Sonucu insan onayına sunar, gönderimi kuyrukla yönetir, sonuçları raporlar ve yorumlar.

> "İstanbul'daki müşterilere bu hafta sonuna özel %20 indirim; SMS ve e-posta, e-postada A/B testi."

Bu tek cümleden sırasıyla şunlar çıkar:

1. Kampanya planı
2. Segment önizlemesi (5.158 ulaşılabilir kişi)
3. Bir SMS ve iki e-posta varyantı
4. Parça parça onay ve planlama
5. Hız sınırlı gönderim
6. Teslim, açılma, tık ve dönüşüm olayları
7. Huni, A/B testi ve Claude'un sonuç özeti

İki temel kural vardır:

- **AI çıktısı her zaman şemaya ve iş kurallarına göre doğrulanır.**
- **Onaysız hiçbir gönderim yapılmaz.**

Uygulamayı yalnızca giriş yapmış kullanıcılar kullanabilir. Yetkiler kişi bazındadır.

## İçindekiler

- [Hızlı başlangıç](#hızlı-başlangıç)
- [Neler yapar](#neler-yapar)
- [Mimari](#mimari)
- [Kullanıcılar ve yetkiler](#kullanıcılar-ve-yetkiler)
- [Kurulum ayrıntıları](#kurulum-ayrıntıları)
- [Kullanım](#kullanım)
- [Testler ve doğrulama](#testler-ve-doğrulama)
- [Gerçek Claude API ile deneme (kanıtlı)](#gerçek-claude-api-ile-deneme-kanıtlı)
- [Gözlemlenebilirlik](#gözlemlenebilirlik)
- [Yük testleri](#yük-testleri)
- [Yapılandırma](#yapılandırma)
- [AI ile çalışma](#ai-ile-çalışma)
- [Yetiştiremediklerim ve bilinen sınırlar](#yetiştiremediklerim-ve-bilinen-sınırlar)
- [Dokümanlar](#dokümanlar)

## Hızlı başlangıç

Tek gereksinim Docker (Compose v2). `.env` dosyası ya da API anahtarı gerekmez.

```sh
git clone <repo-url> smart-campaign-composer && cd smart-campaign-composer
docker compose up -d --build
```

İlk açılışta şunlar olur:

- Migration'lar çalışır.
- 20.000 sahte müşteri ve bir yıllık davranış verisi seed edilir (yaklaşık 10 sn).
- `APP_KEY` ve `WEBHOOK_SECRET` bu kurulum için rastgele üretilir.
- Uygulama mock Claude ve mock SMS/e-posta sağlayıcısıyla açılır.

Sonra:

1. http://127.0.0.1:8000 adresini açın. Henüz kullanıcı olmadığı için **ilk kurulum** sayfası gelir. Burada oluşturduğunuz hesap **yönetici** olur.
2. Yeni kampanya → brief yazın → parçaları onaylayın → "Onayla ve planla". Gönderim, olaylar ve sonuçlar canlı olarak gelir.
3. Kullanıcılar → kullanıcı ekleyin. Geçici şifre e-postası **Mailpit**'e düşer: http://127.0.0.1:8025. O kullanıcıyla girince önce şifresini değiştirmesi istenir.
4. http://127.0.0.1:3000 adresinde Grafana **Genel bakış** dashboard'uyla açılır: kampanyalar, Claude, sistemin sağlığı ve giriş güvenliği tek ekranda.

Anahtar yokken her sayfanın üstünde **"Mock Claude modu"** yazar. Plan, segment ve içerik bu durumda brief'ten kurallarla üretilir ([ADR-0013](docs/adr/0013-runs-without-env-and-api-key.md)). Gerçek Claude için anahtarı ekleyip servisleri yeniden oluşturun:

```sh
cp .env.example .env   # ANTHROPIC_API_KEY=... satırını doldurun
docker compose up -d
```

Bu akışın temiz bir kopyada, `.env` olmadan, tarayıcıda baştan sona çalıştığı [`evidence/fresh-install/`](evidence/fresh-install/RAPOR.md) altında ekran görüntüleriyle kayıtlıdır.

## Neler yapar

| Aşama | Ne olur |
|---|---|
| Brief | Pazarlamacı isteği yazar. Claude eksik bilgi görürse en çok üç tur soru sorar. |
| Plan | Amaç, kanallar, kitle tarifi, ana mesaj, ton, teklif ve A/B kararı (`plan@v1`). |
| Segment | Claude SQL yazmaz. İzinli alan kataloğuna bağlı bir JSON tanım yazar. Tanım doğrulanır, parametreli SQL'e çevrilir ve önizlenir: eşleşen, ulaşılabilir, izinsiz, frekans sınırına takılan (`segment@v1`). |
| İçerik | SMS: GSM-7/UCS-2 hesabı, ret metni dahil en çok 2 parça. E-posta: Claude blok yazar, bloklar marka temasına yerleşir. A/B'de B'nin konusu farklıdır (`content.*@v1`). |
| Onay | Plan, segment ve her içerik ayrı ayrı onaylanır, reddedilir, elle düzenlenir ya da geri bildirimle yeniden ürettirilir. |
| Planlama | Hemen ya da İstanbul saatiyle ileri bir zaman. Gönderim başlayana kadar yeniden planlanabilir ya da taslağa alınabilir. Her aşamada iptal edilebilir. |
| Gönderim | Mesajlar kanal başına 1.000'lik chunk'larla, ortak hız sınırıyla (SMS 50/sn, e-posta 100/sn) mock sağlayıcıya gönderilir. Gönderim anında izin, kara liste, frekans sınırı ve iptal yeniden kontrol edilir. |
| Olaylar | Mock sağlayıcı teslim, hata, açılma, tık, dönüşüm ve abonelikten çıkma olaylarını HMAC imzalı webhook'larla bildirir. Hard bounce adresi kara listeye alır, abonelikten çıkma izni kapatır. |
| Analitik | Kanal ve varyant başına huni, gelir ve zaman çizelgesi; e-posta A/B'si için z-testi. Dashboard son 7/30/90 günü özetler. |
| AI özeti | 48 saat dolunca ya da "Şimdi özetle" ile Claude sonuçları yorumlar, önceki kampanyalarla kıyaslar ve sonraki kampanya için öneri yazar (`summary@v1`). |
| Kullanıcılar | İlk kurulumda yönetici oluşturulur. Yönetici kullanıcı ekler, yetkilerini verir, pasif yapar ya da şifresini sıfırlar. Geçici şifreler e-postayla gider. İki adımlı doğrulama (TOTP) isteğe bağlıdır. |
| Kayıt | Her değişiklik, yapanla birlikte audit log'a yazılır: kullanıcı (adıyla), sistem ya da Claude. Kampanya zaman çizelgesi activity log'a yazılır. |

## Mimari

```mermaid
flowchart LR
    UI["Inertia + React + CASL<br/>(giriş, kampanya, dashboard, Segment Lab, temalar, kullanıcılar)"] -->|"HTTP, oturum"| APP["app<br/>Laravel Go sunucusu"]
    APP -->|"workflow + kuyruk (database)"| PG[("PostgreSQL")]
    WORKER["worker<br/>queue:work"] --> PG
    SCHED["scheduler<br/>schedule:work"] --> PG
    WORKER -->|"plan, segment, içerik, özet"| CLAUDE["Claude API<br/>(anahtar yoksa mock)"]
    APP -->|"Segment Lab, tema sohbeti"| CLAUDE
    WORKER -->|"SendSMS / SendEmail"| MOCK["Mock sağlayıcı"]
    MOCK -.->|"imzalı webhook (gecikmeli job)"| APP
    APP -->|"geçici şifre (SMTP)"| MAILPIT["Mailpit"]
    APP & WORKER -->|"JSON log (stderr)"| ALLOY["Alloy"]
    APP & WORKER -->|"OTLP trace"| ALLOY
    ALLOY --> LOKI["Loki"] & TEMPO["Tempo"]
    PROM["Prometheus"] -->|"/api/metrics, worker:9464"| APP & WORKER
    TEMPO -->|"span metrikleri"| PROM
    GRAFANA["Grafana"] --> PROM & LOKI & TEMPO
```

| Katman | Teknoloji |
|---|---|
| Backend | Laravel Go (beta), Go 1.27. Kuyruk `database` sürücüsüyle çalışır, kampanya akışı Laravel Go Workflows'tadır. Tek imaj üç kez çalışır: `app`, `worker`, `scheduler`. |
| Frontend | Inertia + React + TypeScript + Tailwind. Grafikler recharts, yetkiler `@casl/react` ile. |
| Veritabanı | PostgreSQL 18. Segment motoru `v_customer_segment` view'ı üzerinde çalışır. `activity_logs` aylık partition'lı, `audit_logs` append-only. |
| AI | Claude (resmi Go SDK). Model panelden seçilir (Opus 5.5, Sonnet 5.5, Haiku 5.5); yedek model istemci tarafındadır. Anahtar yoksa kural tabanlı mock çalışır. |
| Gözlemlenebilirlik | Grafana, Loki, Tempo, Prometheus, Alloy. |

### Paketler

| Paket | Görevi |
|---|---|
| `llm` | Claude istemcisi, yapılandırılmış çıktı, düzeltme döngüsü, yedek model, `ai_generations` kaydı. Testler için fake, anahtarsız çalışma için mock. |
| `planning`, `segment`, `content`, `theme`, `insights` | Plan, segment (katalog, doğrulayıcı, derleyici, önizleme), içerik ve SMS ölçümü, marka teması, sonuç özeti. Her biri kendi prompt'u ve şemasıyla. |
| `campaigns` | Kampanyanın durumu, onaylar, düzenlemeler, planlama, iptal. |
| `workflows` | `campaigns.lifecycle` workflow'u. |
| `sending` | Alıcıları yazma, chunk'lar, gönderim job'u, webhook olaylarının işlenmesi. |
| `delivery` | Sağlayıcı arayüzü, mock sağlayıcı ve olay simülasyonu, webhook imzası. |
| `analytics` | Huni, A/B testi, zaman çizelgesi, dashboard. |
| `access` | Yetki middleware'leri (`Requires`, `Admin`, `PasswordChanged`), geçici şifre, kurtarma kodları, QR kodu. |
| `totp` | RFC 6238 tek kullanımlık kodlar (bağımlılıksız). |
| `mails` | Geçici şifre e-postası ve SMTP transport'u (Laravel Go'da SMTP yok). |
| `audit`, `activity` | Değişiklik kaydı ve kampanya zaman çizelgesi. |
| `metrics` | Prometheus metrikleri. |
| `loadtest` | Claude'suz yük testi kampanyası. |

## Kullanıcılar ve yetkiler

Ayrıntılar [ADR-0012](docs/adr/0012-users-permissions-and-two-factor.md)'de.

- **İlk kurulum:** Kullanıcı yokken `/login` kullanıcıyı `/setup`'a gönderir. Burada oluşturulan hesap tek yöneticidir. Kurulum, bir kullanıcı oluşunca kapanır; aynı anda gelen iki kurulum isteğinden yalnızca biri başarılı olur.
- **Kullanıcı ekleme:** Yönetici ad, e-posta ve yetkileri girer. Kullanıcıya 16 karakterlik, 72 saat geçerli bir geçici şifre e-postayla gider. İlk girişte şifresini değiştirmeden hiçbir sayfaya geçemez.
  - Şifre kuyruğa ve loglara yazılmaz.
  - E-posta gönderilemezse kullanıcı yine oluşur. Yönetici "Şifreyi sıfırla" ile şifreyi yeniden gönderir.
- **Pasif yapma:** Kullanıcılar silinmez, pasif yapılır; açık oturumları bir sonraki istekte kapanır. Audit log kullanıcı ID'lerini tutar.
- **İki adımlı doğrulama:** Hesabım → "İki adımlı doğrulamayı aç" → QR kodu okutup kodu girerek açılır. Açılınca 8 tek kullanımlık kurtarma kodu bir kez gösterilir.
  - Aynı kod ikinci kez kabul edilmez.
  - Giriş denemeleri dakikada 5'le sınırlıdır.
  - Yönetici, cihazını kaybeden bir kullanıcının 2FA'sını kapatabilir.
- **Yetkiler (kişi bazlı, rol yok):**

| Yetki | Neyi açar |
|---|---|
| `dashboard.view` | Dashboard |
| `campaigns.view` | Kampanya listesi, detay ve sonuçlar |
| `campaigns.create` | Brief yazma, Claude'un sorularını cevaplama |
| `campaigns.edit` | Plan, segment ve içerik düzenleme ya da yeniden ürettirme, sonuç özeti isteme |
| `campaigns.approve` | Parçaları onaylama ya da reddetme |
| `campaigns.send` | Planlama, zaman değiştirme, taslağa alma, iptal, yeniden deneme |
| `segments.lab` | Segment Lab |
| `themes.manage` | E-posta temaları |
| `settings.brand`, `settings.ai` | Marka ve AI ayarları |
| `audit.view` | Denetim kaydı |

Kullanıcı yönetimi yalnızca yöneticinindir.

- **Sunucu:** Her route `access.Requires` ile kontrol edilir; yetkisiz istek 403 alır.
- **Arayüz:** Aynı liste `resources/js/abilities.ts`'te CASL kurallarına çevrilir. Menü ve butonlar yetkiye göre gösterilir.

## Kurulum ayrıntıları

| Komut | Ne yapar |
|---|---|
| `docker compose up -d --build` (ya da `make up`) | Derlenmiş imajla üretime benzer ortam. Değerlendirme için bu yeterli. |
| `make dev` | Geliştirme ortamı: air ile hot reload, Vite HMR (5173). Migration ve seed'i de çalıştırır. |
| `make fresh` | Veritabanını sıfırlar (kullanıcılar dahil) ve yeniden seed eder. `SEED_CUSTOMERS=n` ile müşteri sayısı değişir. |
| `make down` | Servisleri durdurur; volume'lar kalır. |

| Servis | Adres |
|---|---|
| Uygulama | http://127.0.0.1:8000 |
| Mailpit (e-postalar) | http://127.0.0.1:8025 |
| Vite (geliştirme) | http://127.0.0.1:5173 |
| Grafana (ana sayfa: Genel bakış) | http://127.0.0.1:3000 |
| Prometheus | http://127.0.0.1:9090 |
| Loki / Tempo / Alloy | http://127.0.0.1:3100 · :3200 · :12345 |
| PostgreSQL | 127.0.0.1:5432 |

Bütün portlar yalnızca `127.0.0.1`'e açılır.

**`.env` isteğe bağlıdır.** Compose'daki her değerin bir varsayılanı vardır; `.env`'de verilen değer onun yerine geçer.

- Postgres şifrelerinin varsayılanları yereldir.
- `APP_KEY` ve `WEBHOOK_SECRET` boşsa `docker/app/entrypoint.sh` ilk açılışta üretir ve `app-secrets` volume'unda saklar.
- Compose içinde e-postalar her zaman Mailpit'e gider.

## Kullanım

1. **İlk kurulum / Giriş:** Yönetici hesabını oluşturun ya da giriş yapın.
2. **Kampanyalar → Yeni kampanya:** İsteği yazın. Claude soru sorarsa ekranda cevaplayın.
3. **Onay ekranı:** Plan, segment önizlemesi ve içerikleri inceleyin. Her parçayı onaylayın, düzenleyin ya da geri bildirimle yeniden ürettirin. Plan değişirse segment ve içerik "eski plana göre" olarak işaretlenir.
4. **Onayla ve planla:** "Hemen" ya da bir tarih seçin. Gönderim başlayana kadar zamanı değiştirebilir ya da kampanyayı taslağa alabilirsiniz.
5. **Gönderim:** Sayfa kanal başına kuyrukta, gönderildi, iletildi, başarısız ve atlandı sayılarını 2 saniyede bir yeniler.
6. **Sonuçlar:** Gönderim bitince huni, A/B kartı ve grafikler görünür. "Şimdi özetle" Claude'un yorumunu ister; 48 saat dolunca özet kendiliğinden yazılır.
7. **Dashboard, Segment Lab, Temalar, Marka ve AI ayarları, Denetim, Kullanıcılar, Hesabım:** Menüden açılır. Her kullanıcı yalnızca yetkisi olanları görür.

Terminalden:

| Komut | Ne yapar |
|---|---|
| `make help` | Bütün hedefleri listeler |
| `docker compose -f compose.yaml -f compose.dev.yaml exec app go run . llm:plan "brief"` | Yalnızca planı üretir |
| `… exec app go run . segment:generate "kitle tarifi" --channels=sms,email` | Segment üretir ve önizler |
| `… exec app go run . content:generate "brief"` | Plan → segment → içerik zincirini çalıştırır |
| `make load-send` | Claude'suz bir yük testi kampanyası gönderir (aşağıda) |

## Testler ve doğrulama

```sh
make test
```

`make` yoksa aynı adımlar şunlardır:

```sh
docker compose -f compose.yaml -f compose.dev.yaml up -d --wait postgres
docker compose -f compose.yaml -f compose.dev.yaml run --rm --no-deps -e OTEL_SDK_DISABLED=true app sh -c 'go build ./... && go vet ./... && go test ./...'
docker compose -f compose.yaml -f compose.dev.yaml run --rm --no-deps vite sh -c 'docker/node/ensure-deps.sh && npm run types:check && npm run check'
```

Testler dev konteynerlerinde çalışır. Host'ta Go, Node ya da `.env` gerekmez ve testler gerçek ağa çıkmaz:

- Go: `go build`, `go vet` ve `go test ./...`. Postgres'e karşı çalışır, her test kendi transaction'ındadır.
- Frontend: `npm run types:check` ve `npm run check` (lint, format).
- Fake'ler:
  - Claude için `llm.Fake`.
  - Sağlayıcı için `delivery.Fake`.
  - E-posta için `mailtest`.
  - HTTP için `httpclienttest`.
- Workflow testleri `workflowtest` ile zamanı ileri alarak çalışır.

Neyin test edildiği:

| Alan | Testler |
|---|---|
| AI çıktısının doğrulanması | Şema dışı ya da kuralı çiğneyen çıktı Claude'a geri gönderilir (en çok 3 deneme); yedek model; ret ve kesinti. `llm_generate_test`, `planning`, `segment`, `content`, `insights`. |
| Segment güvenliği | Katalog dışı alan, yanlış operatör, izinsiz kitle; DSL'den parametreli SQL. `segment`, `segment_preview_test`. |
| Onay ve workflow | Parça parça onay, plan değişince bayatlama, planlama, taslağa alma, iptal, yeniden deneme. `campaign_workflow_test`, `campaign_pages_test`. |
| Gönderim güvenilirliği | Idempotency, satır kilidi, hız sınırı, geçici ve kalıcı hata, gönderim anında izin ve frekans kontrolü. `sending_test`. |
| Webhook'lar | HMAC imzası, tekrar eden olay, bilinmeyen mesaj. `webhooks_test`. |
| Kullanıcılar ve yetkiler | Setup yarışı, giriş kısıtlaması, pasif kullanıcı, süresi dolan geçici şifre, zorunlu şifre değişikliği, yetki matrisi (403), e-posta hatası, 2FA replay ve kurtarma kodları. `auth_test`, `permissions_test`, `users_test`, `two_factor_test`, `totp`. |
| Mock Claude | Her prompt'a verdiği cevabın şemaya ve kurallara uyması. `llm_mock_test`. |

Uçtan uca doğrulamalar:

- **Temiz kurulum:** [`evidence/fresh-install/`](evidence/fresh-install/RAPOR.md).
  - `.env` ve anahtar olmadan `docker compose up` ve `make test`.
  - Ardından tarayıcıda 15 adım: kurulum, brief'ten gönderilmiş kampanyaya, kullanıcı ekleme, Mailpit'ten geçici şifre, zorunlu şifre değişikliği, yetkisiz sayfada 403, 2FA ve reddedilen tekrar kodu.
  - Script ([`e2e.mjs`](evidence/fresh-install/e2e.mjs)) Playwright konteynerinde çalışır.
- **Yük testleri:** [`evidence/RAPOR.md`](evidence/RAPOR.md); auth'tan sonraki tam koşunun Grafana görüntüleri [`evidence/grafana/`](evidence/grafana/RAPOR.md).
- **Gerçek Claude:** Bir sonraki bölümde.

`.claude/hooks/` altında değişiklik yapılırsa ayrıca `.claude/hooks/test-hooks.sh` çalıştırılır.

## Gerçek Claude API ile deneme (kanıtlı)

Geliştirme sırasında uygulama gerçek Claude API'siyle çalıştırıldı. 3 Aralık 2026'da 31 çağrı yapıldı (28 Sonnet 5.5, 2 Opus 5.5, 1 Haiku 5.5), toplam maliyet yaklaşık $0,30.

Ekran görüntüleri o gün çalışan geliştirme ortamından alındı ([`evidence/claude-api/`](evidence/claude-api/RAPOR.md), script: [`capture.mjs`](evidence/claude-api/capture.mjs)):

| Görüntü | Ne gösteriyor |
|---|---|
| [01-ai-settings-usage](evidence/claude-api/01-ai-settings-usage.png) | AI ayarlarında son 30 günün model bazında çağrı ve maliyet tablosu |
| [02-campaign-2-ai-calls](evidence/claude-api/02-campaign-2-ai-calls.png) | "İstanbul Hafta Sonu %20 İndirim" kampanyası: Claude'un planı, segmenti, SMS'i, A/B e-postaları, sonuç özeti ve 7 çağrılık AI tablosu. `content.sms@v1` ilk denemede `invalid` döndü, ikinci denemede düzeldi: doğrulama ve düzeltme döngüsü gerçek API'de çalıştı. |
| [03-campaign-3-ai-calls](evidence/claude-api/03-campaign-3-ai-calls.png) | İkinci bir kampanya (Ankara) |
| [04-audit-claude](evidence/claude-api/04-audit-claude.png) | Audit log'da Claude'un yazdığı değişiklikler |
| [05-grafana-claude-call-logs](evidence/claude-api/05-grafana-claude-call-logs.png) | Loki'de `LLM call finished` logları: model, token, maliyet, süre, trace ID |

Kimlik doğrulama eklendikten sonra, 4 Aralık 2026'da gerçek API ile bir koşu daha yapıldı: kampanya, sonuç özeti, Segment Lab ve tema sohbeti için 8 Sonnet 5.5 çağrısı ($0,0897, hepsi ilk denemede kurallara uydu), ardından k6 yük testleri. Dolu Grafana dashboard'ları ve çağrı tablosu [`evidence/grafana-claude-api/`](evidence/grafana-claude-api/RAPOR.md) altında.

Session kayıtlarında da canlı çağrı izni ve sonuçları geçer (`ai-sessions/5ba488df…`, 17:18 UTC civarı; `ai-sessions/ad60f7fe…`, canlı gönderim denemeleri).

## Gözlemlenebilirlik

Grafana (http://127.0.0.1:3000) kurulu gelir. Datasource'lar ve dashboard'lar provisioning ile yüklenir, giriş istemez. Ana sayfa **Genel bakış** dashboard'udur; diğerleri **Smart Campaign Composer** klasöründe ve Genel bakış'ın üstündeki "Diğer dashboard'lar" menüsündedir:

| Dashboard | İçerik |
|---|---|
| **Genel bakış** (ana sayfa) | Tek ekranda: onay bekleyen ve gönderilen kampanyalar, gönderilen mesaj ve iletim oranı; Claude çağrısı, hatalı çıktı, maliyet ve süre; bekleyen ve başarısız işler, HTTP p95 ve hata oranı, tarayıcı hataları; gönderim ve Claude grafikleri; güvenlik (başarılı ve başarısız giriş, başarısız 2FA kodu, kurtarma koduyla giriş, olay logları); hata logları. Uygulamaya, Denetim sayfasına ve Mailpit'e linkler. |
| Gönderim | Kanal başına gönderim hızı ve sonuçları, sağlayıcı ve chunk süreleri, hız sınırı, kuyruk derinliği, webhook olayları, chunk özet logları |
| Claude | Adım ve duruma göre çağrılar, süre, token, maliyet, çağrı logları |
| Uygulama | HTTP trafiği ve süresi (Tempo span metrikleri), aşamaya göre kampanyalar, hata logları, tarayıcı hataları |
| Yük testi | k6 istekleri, sanal kullanıcılar, p95 süreleri ve aynı anda uygulamanın metrikleri |

- Loglar JSON'dur. Loki'de `level` etikettir; `trace_id` ve `campaign_id` structured metadata'dır. Örnek: `{service="worker"} |= "send chunk finished" | json`.
- Log satırındaki `trace_id`'den Tempo'daki trace'e, trace'ten de loglara geçilebilir.
- Metrikler `scc_` önekiyle yazılır: `scc_messages_total`, `scc_llm_requests_total`, `scc_llm_cost_usd_total`, `scc_queue_jobs`… Tam liste [design.md §8](docs/design.md#8-log-ve-observability)'de.
- Tarayıcı hataları `/api/client-errors` üzerinden Loki'ye düşer.
- Beş dashboard'un tam bir koşudan (kurulum, kampanya, 25K mesajlık yük gönderimi, k6 okuma ve webhook testleri) sonraki görüntüleri: [`evidence/grafana/`](evidence/grafana/RAPOR.md).
- Giriş denemeleri (`Sign-in failed.`, `Two-factor challenge failed.`) kullanıcı ID'siyle loglanır. Şifre ve kod hiçbir zaman loglanmaz.

## Yük testleri

k6, Compose servisi olarak değil, compose ağına bağlanan tek seferlik bir `grafana/k6` konteynerinde çalışır ve metriklerini Prometheus'a yazar ("Yük testi" dashboard'u). Host'a kurulum gerekmez.

```sh
make load-send                          # Claude'suz kampanya: bütün müşteriler, SMS + e-posta; sağlayıcı ID'lerini dışa aktarır
make load-send LOAD_ARGS="--channels=sms --cities=Ankara,İzmir --ab"
make k6-reads CAMPAIGN_ID=2 VUS=20 LOAD_EMAIL=... LOAD_PASSWORD=...   # dashboard, kampanya sonuç sayfası ve segment önizlemesi aynı anda
make k6-webhooks RATE=300               # son load-send kampanyasının mesajlarına imzalı olaylar
```

Yük testleri geliştirme ortamında çalışır (`make dev`): `load-send` komutu kaynaktan çalışır ve dışa aktardığı mesaj ID'lerini k6 host'taki `storage/` klasöründen okur.

`k6-reads` sayfaları açmadan önce her sanal kullanıcı için bir kez giriş yapar ve oturum çerezini koşu boyunca tutar. Bu kullanıcının dashboard, kampanya ve Segment Lab yetkileri olmalı, 2FA'sı kapalı olmalı; ilk kurulumda oluşturulan yönetici yeterlidir. `CAMPAIGN_ID`, `load-send`'in oluşturduğu kampanyanın numarasıdır (kampanya listesinde). Sonuçlar Grafana'daki **Yük testi** dashboard'unda görünür.

`load-send`'i başlatıp gönderim sürerken başka bir terminalde `k6-reads` çalıştırmak, okumaların gönderimle veritabanı için yarışmasını gösterir.

### Sonuçlar

Aşağıdaki ölçümler kimlik doğrulama eklenmeden önce alındı. Ortam: Apple Silicon dizüstü, Docker Desktop, 20.000 sahte müşteri, `QUEUE_CONCURRENCY=4`, mock sağlayıcı olayları açık.

Auth eklendikten sonra 4 Aralık 2026'da üç senaryo yeniden koşuldu ve eşiklerin hepsi geçti:

- `load-send`: 25.195 mesaj, 4 dk 40 sn; SMS 48,7/sn, e-posta 49,3/sn.
- `k6-reads`: gönderim bittikten sonra, girişle. Kontrollerin %100'ü geçti, hatalı istek yok. p95: dashboard 619 ms, kampanya sayfası 1,12 sn, segment önizlemesi 414 ms.
- `k6-webhooks RATE=300`: 24.300 istek, hata yok, p95 3,9 ms.

Kampanya sayfası p95'i ilk ölçümden yüksek çıktı: bu kez sayfa 25.000 mesajlık bir yük kampanyasının sonuçlarıydı.

**Toplu gönderim** (`make load-send`)

| | İlk sürüm (ardışık chunk'lar) | Kanal başına sırayla chunk'lar |
|---|---|---|
| Mesaj | 24.820 (13.383 SMS, 11.437 e-posta) | 24.071 (12.877 SMS, 11.194 e-posta) |
| Mesajların yazılması | 0,56 sn | 0,58 sn |
| Batch süresi | 6 dk 5 sn | 4 dk 25 sn |
| SMS hızı | 44/sn | 48,6/sn (sınır 50) |
| E-posta hızı | 95/sn, SMS bittikten sonra | 55/sn, baştan SMS ile birlikte |

İlk ölçüm, ilk chunk'ların hepsinin SMS olduğunu ve e-posta kapasitesinin boş kaldığını gösterdi. Bunun üzerine chunk'lar kanal başına ayrılıp sırayla dizildi ([ADR-0007](docs/adr/0007-chunked-rate-limited-sending.md)). Bir chunk tek goroutine'de yaklaşık 25–30 mesaj/sn işler. İki kanalı birden sınırında çalıştırmak için `QUEUE_CONCURRENCY` 6–8 önerilir.

**Okumalar** (`make k6-reads`; 20 + 20 + 5 sanal kullanıcı, 1 dakika, bir yük kampanyası gönderilirken)

| Senaryo | p95 | Eşik |
|---|---|---|
| Dashboard | 193–398 ms | < 1,5 sn |
| Kampanya sonuç sayfası | 399–634 ms | < 2 sn |
| Segment önizlemesi | 111–180 ms | < 5 sn |

Hatalı istek olmadı; saniyede yaklaşık 40 istek işlendi. Aralıklar iki koşunun sonucudur; ikincisinde veritabanında bir yük kampanyası daha vardı.

**Webhook'lar** (`make k6-webhooks`; %85 yeni olay, %10 tekrar, %5 bilinmeyen mesaj)

| Hedef hız | Gerçekleşen | p95 | Hata |
|---|---|---|---|
| 300 olay/sn | 243 istek/sn ortalama, 24.296 istek | 4,0 ms | 0 |
| 1.500 olay/sn | 1.198 istek/sn ortalama, 119.850 istek | 4,0 ms | 0 |

Ortalama, artış ve düşüş aşamalarını da içerir. Bu hızlarda webhook ucu darboğaz değil.

## Yapılandırma

`.env.example` bütün anahtarları açıklamalarıyla içerir. Öne çıkanlar:

| Anahtar | Varsayılan | Ne yapar |
|---|---|---|
| `ANTHROPIC_API_KEY` | boş | Boşsa mock Claude çalışır. |
| `LLM_DRIVER` | `anthropic` | `mock` anahtar olsa bile mock'u kullanır; `fake` testler içindir. |
| `LLM_MODEL`, `LLM_FALLBACK_MODEL` | Opus 5.5, Sonnet 5.5 | Panel bir seçim kaydedene kadar geçerli modeller |
| `APP_KEY`, `WEBHOOK_SECRET` | üretilir | Boşsa entrypoint kurulum başına üretir. |
| `TRUSTED_HOSTS` | compose'da `app` | `APP_URL` dışında cevap verilen host'lar (webhook'lar, Prometheus) |
| `MAIL_MAILER`, `SMTP_HOST`, `SMTP_PORT` | compose'da `smtp`, `mailpit`, 1025 | Geçici şifre e-postaları |
| `SEND_SMS_PER_SECOND`, `SEND_EMAIL_PER_SECOND` | 50, 100 | Sağlayıcı hız sınırları (bütün worker'lar için ortak) |
| `SEND_CHUNK_SIZE` | 1000 | Bir gönderim job'unun mesaj sayısı |
| `QUEUE_CONCURRENCY` | 4 | Worker'ın aynı anda çalıştırdığı job sayısı |
| `MOCK_PERMANENT_ERROR_RATE`, `MOCK_TRANSIENT_ERROR_RATE` | 0.01, 0.002 | Mock sağlayıcının ret oranları |
| `MOCK_EVENTS`, `MOCK_SMS_EVENTS`, `MOCK_EMAIL_EVENTS` | açık | Mock olaylar ve oranları |
| `SUMMARY_WINDOW` | 48h | Gönderimden sonra özetin kendiliğinden yazılma süresi |
| `METRICS_ADDR` | :9464 | Worker'ın metrik portu (yalnızca compose ağında) |

## AI ile çalışma

- **[DECISIONS.md](DECISIONS.md):** Teknik kararlar, alternatifleri ve tercih nedenleri. Her kararın kimden çıktığı yazılıdır: kullanıcı, AI'ın önerisi kabul edildi ya da AI'ın önerisi reddedildi. AI'ın hatalarının nasıl yakalandığı da oradadır.
- **[ai-sessions/](ai-sessions/README.md):** Bütün Claude Code oturumlarının ham export'ları ve claude.ai planlama oturumunun paylaşım linki.
- **AI ajanları için kurallar:**
  - `CLAUDE.md` ve `AGENTS.md`.
  - `.claude/hooks/`: geçmişi yeniden yazmayı, `.env` okumayı ve repo dışına çıkmayı engeller; oturumları maskeleyip export eder.
  - `.claude/skills/` ve `.agents/skills/`.

## Yetiştiremediklerim ve bilinen sınırlar

- **Yetkiler modül bazında.** Kampanya bazında yetki ("yalnızca kendi kampanyasını onaylasın") ve rol tanımı yok. Dört göz kuralı da zorunlu değil: hem onaylama hem gönderme yetkisi olan bir kişi kampanyayı tek başına gönderebilir.
- **Kendi kendine şifre sıfırlama yok.** Şifresini unutan kullanıcının şifresini yönetici sıfırlar. E-posta adresi doğrulaması da yok; adresi yönetici girer.
- **Yönetici devredilemez.** Tek yönetici var; yönetici rolü başka kullanıcıya devredilemez.
- **SMTP transport'u yerel içindir.** TLS ve kimlik doğrulama yapmaz, yalnızca Mailpit'e gönderir. Gerçek bir sağlayıcı için Laravel Go'nun Resend/SES mailer'ı seçilmeli.
- **Mock Claude'un içeriği kalıptır.** Mock, kuralları sağlayan ama sabit kalıplardan oluşan metinler yazar. Plan ve segment kalitesini görmek için gerçek anahtar gerekir.
- **Kanıtların bir kısmı auth'tan önce.** Gerçek Claude ekran görüntüleri ve ayrıntılı yük testi raporu (`evidence/RAPOR.md`) kimlik doğrulama eklenmeden önce alındı. Auth'tan sonra yük senaryoları yalnızca özet olarak yeniden koşuldu (yukarıda); ham çıktıları `evidence/`'a eklenmedi.
- **Frontend unit testi yok.** Frontend tip kontrolü ve lint'ten geçer. Ekranlar ve sunucu arasındaki akış, feature testlerinin Inertia prop kontrolleri ve `evidence/fresh-install/e2e.mjs` ile doğrulanır. E2E script'i `make test`'in parçası değildir; çalışan bir stack ve Playwright konteyneri ister.
- **Analitik okuma anında hesaplanır.** Yüz binlerce mesajın üzerinde indeks ve kısa süreli cache gerekebilir ([ADR-0009](docs/adr/0009-analytics-on-read.md)).
- **Yük testi seed müşterilerine yazar.** Yük testi kampanyaları seed müşterilerine mesaj yazar; frekans sınırı 7 gün olan kampanyalar bu müşterileri bir hafta atlar. Gerekirse `make fresh` çalıştırın.
- **Vite yeni klasörü görmeyebilir.** Geliştirme ortamında `resources/js/pages/` altına yeni bir klasör eklenince Vite bunu bind mount üzerinden görmeyebilir. Çözüm: `resources/js/app.tsx`'e `touch` ya da `docker compose … restart vite`.
- **k6 sürümü sabitlendi.** k6'nın `experimental-prometheus-rw` çıktısı k6 v3'te kalkacak; imaj `grafana/k6:2.4.0`'a sabitlendi.
- **graphify kurulmadı.** Planlamada kod haritası için graphify kararlaştırılmıştı, kurulmadı.
- **Grafana herkese açık.** Grafana anonim Admin'dir; yalnızca `127.0.0.1`'e açık olduğu için yerel kullanım içindir.

## Dokümanlar

- [DECISIONS.md](DECISIONS.md): Önemli kararlar, alternatifler ve gerekçeler; kararların kimden çıktığı.
- [docs/design.md](docs/design.md): Bütün tasarım: modüller, veri modeli, DTO'lar, workflow, log stratejisi, Docker.
- [docs/adr/](docs/adr/README.md): Mimari karar kayıtları (13 ADR).
- [evidence/](evidence/): Yük testi raporu, gerçek Claude kanıtları, temiz kurulum uçtan uca kaydı, Grafana dashboard görüntüleri (mock ve gerçek Claude ile).
- [ai-sessions/](ai-sessions/README.md): AI oturumlarının export'ları.
- `AGENTS.md` ve `CLAUDE.md`: Bu repoda çalışan AI ajanları için kurallar.
- [design-system/smart-campaign-composer/MASTER.md](design-system/smart-campaign-composer/MASTER.md): Panelin tasarım sistemi (renk, tipografi, bileşen ve UX kuralları).
- `.claude/skills/`: Projeyle gelen Claude Code skill'leri. UI UX Pro Max (`ui-ux-pro-max`, `design-system`, `ui-styling` ve diğerleri) `npx ui-ux-pro-max-cli@2.15.0 init --ai claude` ile kuruldu; tasarım sistemi bunlarla çıkarıldı.
