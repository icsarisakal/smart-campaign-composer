# Smart Campaign Composer

Pazarlamacının doğal dille yazdığı kampanya isteğini Claude ile bir plana, hedef segmente ve SMS/e-posta içeriğine dönüştüren; sonucu insan onayına sunan, gönderimi kuyrukla yöneten ve sonuçları raporlayıp yorumlayan sistem.

> "İstanbul'daki müşterilere bu hafta sonuna özel %20 indirim; SMS ve e-posta, e-postada A/B testi."

Bu tek cümleden: plan → segment önizlemesi (5.158 ulaşılabilir kişi) → SMS ve iki e-posta varyantı → parça parça onay → planlama → hız sınırlı gönderim → teslim, açılma, tık ve dönüşüm olayları → huni, A/B testi ve Claude'un sonuç özeti.

İki temel kural: **AI çıktısı her zaman şemaya ve iş kurallarına göre doğrulanır; onaysız hiçbir gönderim yapılmaz.**

## İçindekiler

- [Neler yapar](#neler-yapar)
- [Mimari](#mimari)
- [Kurulum](#kurulum)
- [Kullanım](#kullanım)
- [Testler](#testler)
- [Gözlemlenebilirlik](#gözlemlenebilirlik)
- [Yük testleri](#yük-testleri)
- [Yapılandırma](#yapılandırma)
- [Bilinen sınırlar](#bilinen-sınırlar)
- [Dokümanlar](#dokümanlar)

## Neler yapar

| Aşama | Ne olur |
|---|---|
| Brief | Pazarlamacı isteği yazar. Claude eksik bilgi görürse en çok üç tur soru sorar. |
| Plan | Amaç, kanallar, kitle tarifi, ana mesaj, ton, teklif, A/B kararı (`plan@v1`). |
| Segment | Claude SQL değil, izinli alan kataloğuna bağlı bir JSON tanım yazar; tanım doğrulanır, parametreli SQL'e çevrilir ve önizlenir: eşleşen, ulaşılabilir, izinsiz, frekans sınırına takılan (`segment@v1`). |
| İçerik | SMS: GSM-7/UCS-2 hesabı, ret metni dahil en çok 2 parça. E-posta: Claude blok yazar, bloklar marka temasına yerleşir; A/B'de B'nin konusu farklıdır (`content.*@v1`). |
| Onay | Plan, segment ve her içerik ayrı onaylanır, reddedilir, elle düzenlenir ya da geri bildirimle yeniden ürettirilir. |
| Planlama | Hemen ya da İstanbul saatiyle ileri bir zaman. Gönderim başlayana kadar yeniden planlanabilir ya da taslağa alınabilir; her aşamada iptal edilebilir. |
| Gönderim | Mesajlar yazılır, kanal başına 1.000'lik chunk'larla, ortak hız sınırıyla (SMS 50/sn, e-posta 100/sn) mock sağlayıcıya gönderilir. Gönderim anında izin, kara liste, frekans sınırı ve iptal yeniden kontrol edilir. |
| Olaylar | Mock sağlayıcı teslim, hata, açılma, tık, dönüşüm ve abonelikten çıkma olaylarını HMAC imzalı webhook'larla bildirir. Hard bounce adresi kara listeye alır, abonelikten çıkma izni kapatır. |
| Analitik | Kanal ve varyant başına huni, gelir, zaman çizelgesi; e-posta A/B'si için z-testi. Dashboard son 7/30/90 günü özetler. |
| AI özeti | 48 saat dolunca ya da "Şimdi özetle" ile Claude sonuçları yorumlar, önceki kampanyalarla kıyaslar ve sonraki kampanya için öneri yazar (`summary@v1`). |
| Kayıt | Her değişiklik kimin yaptığıyla (siz, sistem, Claude) audit log'a; kampanya zaman çizelgesi activity log'a yazılır. |

## Mimari

```mermaid
flowchart LR
    UI["Inertia + React<br/>(kampanya, dashboard, Segment Lab, temalar, /audit)"] -->|HTTP| APP["app<br/>Laravel Go sunucusu"]
    APP -->|"workflow + kuyruk (database)"| PG[("PostgreSQL")]
    WORKER["worker<br/>queue:work"] --> PG
    SCHED["scheduler<br/>schedule:work"] --> PG
    WORKER -->|"plan, segment, içerik, özet"| CLAUDE["Claude API"]
    APP -->|"Segment Lab, tema sohbeti"| CLAUDE
    WORKER -->|"SendSMS / SendEmail"| MOCK["Mock sağlayıcı"]
    MOCK -.->|"imzalı webhook (gecikmeli job)"| APP
    APP & WORKER -->|"JSON log (stderr)"| ALLOY["Alloy"]
    APP & WORKER -->|"OTLP trace"| ALLOY
    ALLOY --> LOKI["Loki"] & TEMPO["Tempo"]
    PROM["Prometheus"] -->|"/api/metrics, worker:9464"| APP & WORKER
    TEMPO -->|"span metrikleri"| PROM
    GRAFANA["Grafana"] --> PROM & LOKI & TEMPO
```

- **Backend:** Laravel Go (beta), Go 1.27. Kuyruk `database` sürücüsü, kampanya akışı Laravel Go Workflows. Tek imaj üç kez çalışır: `app`, `worker`, `scheduler`.
- **Frontend:** Inertia + React + TypeScript + Tailwind; grafikler recharts.
- **Veritabanı:** PostgreSQL 18. Segment motoru `v_customer_segment` view'ı üzerinde çalışır; `activity_logs` aylık partition'lı, `audit_logs` append-only.
- **AI:** Claude (resmi Go SDK). Model panelden seçilir (Opus 5.5, Sonnet 5.5, Haiku 5.5), istemci taraflı yedek model.
- **Gözlemlenebilirlik:** Grafana, Loki, Tempo, Prometheus, Alloy.

Kampanya bir workflow run'ıdır: üretim → onay döngüsü → planlı bekleme → gönderim → sonuç. Komutlar tek bir inbox'tan sırayla işlenir; ayrıntılar [design.md §7](docs/design.md#7-kampanya-workflowu-campaignslifecycle).

### Paketler

| Paket | Görevi |
|---|---|
| `llm` | Claude istemcisi, yapılandırılmış çıktı, düzeltme döngüsü, yedek model, `ai_generations` kaydı, fake |
| `planning`, `segment`, `content`, `theme`, `insights` | Plan, segment (katalog, doğrulayıcı, derleyici, önizleme), içerik ve SMS ölçümü, marka teması, sonuç özeti; her biri kendi prompt ve şemasıyla |
| `campaigns` | Kampanyanın durumu, onaylar, düzenlemeler, planlama, iptal |
| `workflows` | `campaigns.lifecycle` workflow'u |
| `sending` | Alıcıları yazma, chunk'lar, gönderim job'u, webhook olaylarının işlenmesi |
| `delivery` | Sağlayıcı arayüzü, mock sağlayıcı ve olay simülasyonu, webhook imzası |
| `analytics` | Huni, A/B testi, zaman çizelgesi, dashboard |
| `audit`, `activity` | Değişiklik kaydı ve kampanya zaman çizelgesi |
| `metrics` | Prometheus metrikleri |
| `loadtest` | Claude'suz yük testi kampanyası |

## Kurulum

Gereksinimler: Docker (Compose v2) ve `make`. Go ve Node host'ta gerekmez; her şey konteynerde çalışır.

```sh
cp .env.example .env
```

`.env`'de en az şunları doldurun:

| Anahtar | Not |
|---|---|
| `POSTGRES_PASSWORD`, `POSTGRES_READONLY_PASSWORD` | Compose bunlar olmadan başlamaz. |
| `ANTHROPIC_API_KEY` | Boşsa Claude çağrıları yapılamaz (fake devreye girer, cevap vermez). |
| `WEBHOOK_SECRET` | `openssl rand -hex 32` ile üretin. Boşsa bütün webhook'lar reddedilir ve mock olaylar işlenmez. |

```sh
make dev     # geliştirme ortamı: air ile hot reload, Vite HMR; migration'ları da çalıştırır
make fresh   # veritabanını sıfırlar, 20.000 sahte müşteriyle doldurur (SEED_CUSTOMERS=n ile değişir)
```

Sonra http://127.0.0.1:8000 adresini açın.

| Servis | Adres |
|---|---|
| Uygulama | http://127.0.0.1:8000 |
| Vite (geliştirme) | http://127.0.0.1:5173 |
| Grafana | http://127.0.0.1:3000 |
| Prometheus | http://127.0.0.1:9090 |
| Loki / Tempo / Alloy | http://127.0.0.1:3100 · :3200 · :12345 |
| PostgreSQL | 127.0.0.1:5432 |

Bütün portlar yalnızca `127.0.0.1`'e açılır. `make up` derlenmiş imajla üretime benzer ortamı başlatır.

## Kullanım

1. **Kampanyalar → Yeni kampanya:** isteği yazın. Claude soru sorarsa ekranda cevaplayın.
2. **Onay ekranı:** plan, segment önizlemesi ve içerikleri inceleyin. Her parçayı onaylayın, düzenleyin ya da geri bildirimle yeniden ürettirin. Plan değişirse segment ve içerik "eski plana göre" işaretlenir.
3. **Onayla ve planla:** "Hemen" ya da bir tarih seçin. Gönderim başlayana kadar zamanı değiştirebilir ya da taslağa alabilirsiniz.
4. **Gönderim:** sayfa kanal başına kuyrukta, gönderildi, iletildi, başarısız ve atlandı sayılarını 2 saniyede bir yeniler.
5. **Sonuçlar:** gönderim bitince huni, A/B kartı ve grafikler görünür. "Şimdi özetle" Claude'un yorumunu ister; 48 saat dolunca özet kendiliğinden yazılır.
6. **Dashboard, Segment Lab, Temalar, Marka ve AI ayarları, Denetim** menüden.

Terminalden:

| Komut | Ne yapar |
|---|---|
| `make help` | Bütün hedefler |
| `docker compose -f compose.yaml -f compose.dev.yaml exec app go run . llm:plan "brief"` | Yalnızca planı üretir |
| `… exec app go run . segment:generate "kitle tarifi" --channels=sms,email` | Segment üretir ve önizler |
| `… exec app go run . content:generate "brief"` | Plan → segment → içerik zinciri |
| `make load-send` | Claude'suz bir yük testi kampanyası gönderir (aşağıda) |

## Testler

```sh
make test
```

Dev konteynerlerinde `go build`, `go vet`, `go test ./...` (Postgres'e karşı, her test kendi transaction'ında) ile `npm run types:check` ve `npm run check` çalışır. Testler gerçek ağa çıkmaz: Claude için `llm.Fake`, sağlayıcı için `delivery.Fake`, HTTP için `httpclienttest` kullanılır. Workflow testleri `workflowtest` ile zamanı ileri alarak çalışır.

`.claude/hooks/` altında değişiklik yapılırsa ayrıca `.claude/hooks/test-hooks.sh` çalıştırılır.

## Gözlemlenebilirlik

Grafana'da **Smart Campaign Composer** klasörü:

| Dashboard | İçerik |
|---|---|
| Gönderim | Kanal başına gönderim hızı ve sonuçları, sağlayıcı ve chunk süreleri, hız sınırı, kuyruk derinliği, webhook olayları, chunk özet logları |
| Claude | Adım ve duruma göre çağrılar, süre, token, maliyet, çağrı logları |
| Uygulama | HTTP trafiği ve süresi (Tempo span metrikleri), aşamaya göre kampanyalar, hata logları, tarayıcı hataları |
| Yük testi | k6 istekleri, sanal kullanıcılar, p95 süreleri ve aynı anda uygulamanın metrikleri |

- Loglar JSON'dur; Loki'de `level` etikettir, `trace_id` ve `campaign_id` structured metadata'dır. Örnek: `{service="worker"} |= "send chunk finished" | json`.
- Log satırındaki `trace_id`'den Tempo'daki trace'e, trace'ten loglara geçilebilir.
- Metrikler `scc_` önekiyle: `scc_messages_total`, `scc_llm_requests_total`, `scc_llm_cost_usd_total`, `scc_queue_jobs`… Tam liste [design.md §8](docs/design.md#8-log-ve-observability).
- Tarayıcı hataları `/api/client-errors` üzerinden Loki'ye düşer.

## Yük testleri

k6, Compose servisi olarak değil, compose ağına bağlanan tek seferlik bir `grafana/k6` konteynerinde çalışır ve metriklerini Prometheus'a yazar ("Yük testi" dashboard'u). Host'a kurulum gerekmez.

```sh
make load-send                          # Claude'suz kampanya: bütün müşteriler, SMS + e-posta; sağlayıcı ID'lerini dışa aktarır
make load-send LOAD_ARGS="--channels=sms --cities=Ankara,İzmir --ab"
make k6-reads CAMPAIGN_ID=2 VUS=20      # dashboard, kampanya sonuç sayfası ve segment önizlemesi aynı anda
make k6-webhooks RATE=300               # son load-send kampanyasının mesajlarına imzalı olaylar
```

`load-send`'i başlatıp gönderim sürerken başka bir terminalde `k6-reads` çalıştırmak okumaların gönderimle veritabanı için yarışmasını gösterir.

### Sonuçlar

Ortam: Apple Silicon dizüstü, Docker Desktop, 20.000 sahte müşteri, `QUEUE_CONCURRENCY=4`, mock sağlayıcı olaylarıyla açık.

**Toplu gönderim** (`make load-send`)

| | İlk sürüm (ardışık chunk'lar) | Kanal başına sırayla chunk'lar |
|---|---|---|
| Mesaj | 24.820 (13.383 SMS, 11.437 e-posta) | 24.071 (12.877 SMS, 11.194 e-posta) |
| Mesajların yazılması | 0,56 sn | 0,58 sn |
| Batch süresi | 6 dk 5 sn | 4 dk 25 sn |
| SMS hızı | 44/sn | 48,6/sn (sınır 50) |
| E-posta hızı | 95/sn, SMS bittikten sonra | 55/sn, baştan SMS ile birlikte |

İlk ölçüm, ilk chunk'ların hepsinin SMS olduğunu ve e-posta sınırının boş kaldığını gösterdi; chunk'lar kanal başına ayrılıp sırayla dizildi ([ADR-0007](docs/adr/0007-chunked-rate-limited-sending.md)). Bir chunk tek goroutine'de yaklaşık 25–30 mesaj/sn işler; iki kanalı birden sınırında çalıştırmak için `QUEUE_CONCURRENCY` 6–8 önerilir.

**Okumalar** (`make k6-reads`, 20 + 20 + 5 sanal kullanıcı, 1 dakika, bir yük kampanyası gönderilirken)

| Senaryo | p95 | Eşik |
|---|---|---|
| Dashboard | 193–398 ms | < 1,5 sn |
| Kampanya sonuç sayfası | 399–634 ms | < 2 sn |
| Segment önizlemesi | 111–180 ms | < 5 sn |

Hatalı istek yok, saniyede yaklaşık 40 istek. Aralıklar iki koşunun sonucudur; ikincisinde veritabanında bir yük kampanyası daha vardı.

**Webhook'lar** (`make k6-webhooks`, %85 yeni olay, %10 tekrar, %5 bilinmeyen mesaj)

| Hedef hız | Gerçekleşen | p95 | Hata |
|---|---|---|---|
| 300 olay/sn | 243 istek/sn ortalama, 24.296 istek | 4,0 ms | 0 |
| 1.500 olay/sn | 1.198 istek/sn ortalama, 119.850 istek | 4,0 ms | 0 |

Ortalama, artış ve düşüş aşamalarını da içerir. Bu hızlarda webhook ucu darboğaz değil.

## Yapılandırma

`.env.example` bütün anahtarları açıklamalarıyla içerir. Öne çıkanlar:

| Anahtar | Varsayılan | Ne yapar |
|---|---|---|
| `LLM_MODEL`, `LLM_FALLBACK_MODEL` | Opus 5.5, Sonnet 5.5 | Panel bir seçim kaydedene kadar geçerli modeller |
| `SEND_SMS_PER_SECOND`, `SEND_EMAIL_PER_SECOND` | 50, 100 | Sağlayıcı hız sınırları (bütün worker'lar için ortak) |
| `SEND_CHUNK_SIZE` | 1000 | Bir gönderim job'unun mesaj sayısı |
| `QUEUE_CONCURRENCY` | 4 | Worker'ın aynı anda çalıştırdığı job sayısı |
| `MOCK_PERMANENT_ERROR_RATE`, `MOCK_TRANSIENT_ERROR_RATE` | 0.01, 0.002 | Mock sağlayıcının ret oranları |
| `MOCK_EVENTS`, `MOCK_SMS_EVENTS`, `MOCK_EMAIL_EVENTS` | açık | Mock olaylar ve oranları |
| `SUMMARY_WINDOW` | 48h | Gönderimden sonra özetin kendiliğinden yazılma süresi |
| `METRICS_ADDR` | :9464 | Worker'ın metrik portu (yalnızca compose ağında) |

## Bilinen sınırlar

- Tek kullanıcı; kimlik doğrulama ve roller kapsam dışı.
- SMS ve e-posta sağlayıcıları mock'tur; gerçek gönderim yapılmaz. Telefonlar rastgele, e-postalar `@example.com`'dur.
- Analitik okuma anında hesaplanır; yüz binlerce mesajın üzerinde indeks ve kısa süreli cache gerekebilir ([ADR-0009](docs/adr/0009-analytics-on-read.md)).
- Yük testi kampanyaları gerçek müşterilere (seed) mesaj yazar; frekans sınırı 7 gün olan kampanyalar bu müşterileri bir hafta atlar. Gerekirse `make fresh`.
- Geliştirme ortamında `resources/js/pages/` altına yeni bir klasör eklenince Vite bunu bind mount üzerinden görmeyebilir; `resources/js/app.tsx`'e `touch` ya da `docker compose … restart vite`.
- k6'nın `experimental-prometheus-rw` çıktısı k6 v3'te kalkacak; imaj `grafana/k6:2.4.0`'a sabitlendi.

## Dokümanlar

- [docs/design.md](docs/design.md): bütün tasarım kararları (modüller, veri modeli, DTO'lar, workflow, log stratejisi, Docker).
- [docs/adr/](docs/adr/README.md): mimari karar kayıtları.
- `AGENTS.md` ve `CLAUDE.md`: bu repoda çalışan AI ajanları için kurallar.
- [design-system/smart-campaign-composer/MASTER.md](design-system/smart-campaign-composer/MASTER.md): panelin tasarım sistemi (renk, tipografi, bileşen ve UX kuralları).
- `.claude/skills/`: projeyle gelen Claude Code skill'leri. UI UX Pro Max (`ui-ux-pro-max`, `design-system`, `ui-styling` ve diğerleri) `npx ui-ux-pro-max-cli@2.15.0 init --ai claude` ile kuruldu; tasarım sistemi bunlarla çıkarıldı.
