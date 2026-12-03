# Smart Campaign Composer: Tasarım Kararları

Bu doküman, kodlamaya başlamadan önce alınan kararların özetidir. Yeni bir karar alındığında ya da bir karar değiştiğinde burası güncellenir. Büyük kararların gerekçesi `docs/adr/` altında ayrıca tutulur.

## 1. Amaç

Pazarlamacı kampanya isteğini doğal dille yazar. Sistem Claude API ile bunu yapılandırılmış bir plana, hedef segmente ve SMS/e-posta içeriğine dönüştürür. Sonuç insan onayına sunulur, onaylanınca gönderim kuyrukla yönetilir ve sonuçlar raporlanır.

İki temel kural:
- **AI çıktısı her zaman şemaya göre doğrulanır.**
- **Onaysız hiçbir gönderim yapılmaz.**

## 2. Teknoloji

| Katman | Seçim | Not |
|---|---|---|
| Backend | Laravel Go (beta) | Sürüm `go.mod`'da sabit, Go 1.27+. Framework'ün karşılamadığı yer native Go ile kendi paketinde yazılır. |
| Frontend | Inertia + React + TypeScript + Tailwind | Laravel Go varsayılanı. Ayrı SPA yok. |
| Veritabanı | PostgreSQL | |
| Kuyruk | Laravel Go `database` sürücüsü | Redis yok. |
| Kampanya akışı | Laravel Go Workflows | Bölüm 7. |
| AI | Claude API | `llm` paketinde bir arayüzün arkasında; testte fake. |
| SMS / e-posta | Kendi provider arayüzümüz + mock | Framework'ün `sms` paketi sadece Telnyx'i destekliyor, `mail` paketinde SMTP yok. |
| Audit / activity log | PostgreSQL | Bölüm 8. |
| Observability | Grafana, Loki, Tempo, Prometheus, Alloy | Sentry yok. |
| Stres testi | k6 | Compose dışından çalıştırılır. |

## 3. Modüller

1. **Kampanya Brief:** Doğal dil girişi. Eksik bilgi varsa netleştirme sorusu sorulur.
2. **AI Orkestrasyon:** Claude ile tool use. Çıktı şemalı JSON'dur; doğrulanır, hata olursa en fazla 2 düzeltme denemesi yapılır. Prompt'lar versiyonludur; token ve maliyet loglanır.
3. **Müşteri / Kitle Verisi:** Profil, davranış olayları, SMS/e-posta izni (İYS). Seed verisi sahtedir.
4. **Segment Motoru:** AI SQL yazmaz, JSON DSL üretir. DSL izinli alan kataloğuna göre doğrulanır, sonra parametreli SQL'e çevrilir. Çıktısı önizlemedir: kitle büyüklüğü ve örnek kişiler.
5. **İçerik Üretimi:**
   - SMS: Türkçe karakter varsa 70, yoksa 160 karakter; parça sayısı hesaplanır, ret metni eklenir.
   - E-posta: Marka Teması üzerine kurulur.
   - `{{ad}}` kişiselleştirme.
   - A/B **opsiyonel**, sadece e-postada, kitle 50/50 bölünür.
   - 5a · **Marka Teması:** E-posta HTML/CSS şablonu. Claude ile sohbet ederek ya da HTML/CSS'i elle düzenleyerek güncellenir; versiyon geçmişi ve önizleme vardır.
6. **Onay (insan):** Plan, segment ve içerik ayrı ayrı onaylanır, reddedilir ya da düzeltilir. Tek bir parça geri bildirimle yeniden ürettirilebilir. Elle yapılan düzenleme workflow'dan geçmez: DB güncellenir, version artar, audit log yazılır.
7. **Zamanlama & Durum:** Durumlar `Taslak → Planlandı → Gönderildi`, artı `İptal`.
   - Onay verilince kampanya Planlandı olur.
   - Planlandı'da içerik kilitlidir. İçeriği değiştirmek için kampanya Taslağa geri alınır, bu da yeniden onay gerektirir.
   - İptal her aşamada mümkündür. Gönderim başladıktan sonra Taslağa geri alınamaz.
8. **Gönderim Motoru:** Kuyruk ve batch'ler, rate limit, retry, idempotency. Gönderim anında izin, kara liste ve frekans kontrolü yapılır. Sağlayıcılar mock'tur. Detayları teknik planlamada netleşecek.
9. **Analitik:** Canlı yayın yok. Veri sayfa açılınca ya da yenilenince güncel gelir. Hem dashboard'dan hem kampanya detayından görüntülenir.
10. **AI Sonuç Özeti:** Ölçüm penceresi (**48 saat**) dolunca ya da kullanıcı "Şimdi özetle" deyince Claude sonuçları yorumlar ve sonraki kampanya için öneri yazar.

Kapsam dışı: kimlik doğrulama ve roller (tek kullanıcı), gerçek SMS/e-posta sağlayıcıları, görsel segment builder (JSON düzenleme yeterli), WebSocket/SSE.

## 4. Veri modeli

Oklar yabancı anahtarı gösterir: çocuk tablo → bağlı olduğu tablo (N:1).

**Müşteri verisi**
- `customers`: id, external_id, first_name, last_name, email, phone (E.164), gender, birth_date, city, language, created_at
- `customer_consents` → customers: channel (sms|email), status (opt_in|opt_out), source (iys|form|import), iys_ref, updated_at
- `customer_events` → customers: event_type, properties (jsonb), occurred_at
- `customer_metrics` → customers (PK = FK): total_orders, total_spent, avg_order_value, last_order_at, last_seen_at. Bir job ile hesaplanır.

**Kampanya, segment ve içerik**
- `campaigns` → segments, brand_themes: name, brief, plan (jsonb), status (draft|scheduled|sent|cancelled), channels, ab_test, workflow_run_id, scheduled_at, sending_started_at, sent_at, last_error
- `segments`: name, definition (jsonb DSL), estimated_size, computed_at
- `campaign_contents` → campaigns: channel, variant (A/B), subject, preheader, body_text, body_html, sms_encoding (gsm7|ucs2), sms_parts, approval (pending|approved|rejected), version
- `brand_themes`: name, html, css, variables (jsonb), is_default
- `theme_revisions` → brand_themes: html, css, source (chat|manual), chat_prompt

**Gönderim ve analitik**
- `messages` → campaigns, campaign_contents, customers: channel, to_address, status (queued|sent|delivered|failed), idempotency_key (unique), provider_msg_id, attempts, error, sent_at
- `message_events` → messages: type (delivered|opened|clicked|converted|unsubscribed|failed), payload, occurred_at
- `campaign_stats`: view. message_events'ten kampanya başına sayımları hesaplar.

**AI ve kayıt**
- `ai_generations` → campaigns: step (plan|segment|content|theme|summary), prompt_version, model, request, response, input_tokens, output_tokens, cost_usd, status
- `campaign_insights` → campaigns: summary, recommendations (jsonb)
- `audit_logs`: entity_type, entity_id, action, actor (user|system|ai), diff (jsonb). Append-only.
- `activity_logs`: aylık partition.

**Framework tabloları:** workflow (`workflow_runs`, `workflow_steps`, `workflow_waits`, `workflow_resumes`, `workflow_attributes`) ve kuyruk tabloları.

## 5. Segment Motoru DTO'ları

- **SegmentFieldCatalogDTO:** Claude'a ve motora verilen izinli alanlar: `field`, `label`, `type`, `operators[]`, `enum_values?`.
- **SegmentDefinitionDTO:** Claude'un ürettiği kural; `segments.definition` alanına yazılır.
  - `version`
  - `channel`: sms | email
  - `match`: all | any
  - `conditions[]`: ConditionDTO
  - `events[]`: EventConditionDTO
  - `exclude`: { `no_consent`, `freq_cap_days` }
- **ConditionDTO:** `field`, `operator`, `value`.
- **EventConditionDTO:** `event_type`, `did`, `within_days`, `min_count`, `filters[]`.
- **CustomerSegmentViewDTO:** Motorun değerlendirdiği düzleştirilmiş müşteri. `v_customer_segment` view'ı customers, customer_metrics ve customer_consents'ten üretilir.
- **SegmentPreviewDTO:** Motorun döndürdüğü önizleme.
  - `segment_id`, `total_matched`
  - `reachable_sms`, `reachable_email`, `excluded_no_consent`
  - `sample[]` (10 kişi)
  - `warnings[]`

Motorun adımları: DSL'i katalogla doğrula, parametreli SQL'e çevir, view üzerinde çalıştır, izinsizleri ve frekans sınırına takılanları ele.

## 6. Durum geçişleri

```
Taslak ──onay──▶ Planlandı ──gönderim biter──▶ Gönderildi
  ▲                 │
  └──geri al────────┘   (yalnızca gönderim başlamadan)
Taslak / Planlandı / gönderim sırası ──▶ İptal
```

## 7. Kampanya workflow'u: `campaigns.lifecycle`

Her kampanya bir workflow run'ıdır. UI'daki durumu `campaigns.status` tutar.

**Faz 1 · Üretim (Taslak)**
- `plan` step'i çalışır. Brief eksikse `WaitFor clarify` ile kullanıcının cevapları beklenir, ardından plan yeniden üretilir.
- `segment` step'i çalışır.
- `content.sms`, `content.email.A` ve `content.email.B` paralel çalışır (`run.Go`). B sadece A/B açıksa çalışır.

**Faz 2 · Onay döngüsü (Taslak, süresiz bekler)**
- `Inbox: review` kararları dinler.
  - `regenerate`: `regenerate.<parça>.<n>` step'i çalışır.
  - `approve`: Faz 3'e geçilir.
  - `cancel`: run biter.

**Faz 3 · Planlandı (içerik kilitli)**
- `schedule.window.<n>` step'i `scheduled_at`'e kalan süreyi hesaplar. Ardından `Inbox: control` bu süre boyunca dinlenir (NextWithin).
  - "saat değişti": süre yeniden hesaplanır.
  - "Taslağa geri al": Faz 2'ye dönülür.
  - `cancel`: run biter.
  - Süre doldu: Faz 4'e geçilir.
- Hemen gönderimde kalan süre 0'dır.

**Faz 4 · Gönderim**
- `recipients.resolve` step'i:
  - `sending_started_at` alanını `FOR UPDATE` kilidiyle set eder. "Taslağa geri al" isteği de bu kilidi kontrol eder; gönderim başladıysa 409 döner.
  - İzin ve frekans filtresini uygular.
  - `messages` satırlarını yazar; idempotency_key `campaign:customer:channel:variant` biçimindedir.
- `send.dispatch` step'i 1000'lik `SendChunk` job'larından bir batch gönderir.
- `WaitFor sent` batch'i bekler; batch'in `Then` callback'i `Resume` çağırır.
- Durum Gönderildi olur.
- `SendChunk` job'u: sağlayıcı limiti `rate.Attempt` ile uygulanır; zaten gönderilmiş mesaj atlanır. İptalde kalan batch durur.

**Faz 5 · Sonuç (Gönderildi)**
- `WaitWithin summarize` 48 saat ya da "Şimdi özetle" bekler.
- `summary` step'i istatistikleri toplar, Claude yorumu `campaign_insights`'a yazılır.

**Kurallar**
- Workflow kodu her seferinde baştan yeniden oynatılır (replay). Bu yüzden tüm I/O step içinde yapılır, dallanma yalnızca step sonuçlarına ve inbox değerlerine göre olur, step adları benzersizdir.
- Step'ler varsayılan olarak 3 kez denenir; Claude'un 429/503 yanıtlarında `RetryAfter` kullanılır.
- Workflow kalıcı olarak başarısız olursa kampanya Taslak'ta kalır ve `last_error` doldurulur. UI'daki "tekrar dene" `workflow:retry` çalıştırır.

## 8. Log ve observability

| Tür | Nerede | Nasıl |
|---|---|---|
| Audit log | PostgreSQL `audit_logs` | Değişiklikle aynı transaction'da yazılır (`ListenAtDispatch`). Append-only: UPDATE/DELETE yetkisi yok ve bir trigger engeller. Toplu yazmalarda event tetiklenmez, kayıt elle yazılır. |
| Activity log | PostgreSQL `activity_logs` | Asenkron: tamponlanır, bir tick ile toplu yazılır (`RunOnShutdown`). Kampanya zaman çizelgesi buradan okunur. |
| Uygulama logları | Loki | `LOG_FORMAT=json` ile stderr'e yazılır, Alloy toplar. Her satırda `trace_id` ve `campaign_id` bulunur. |
| Trace | Tempo | OTLP. HTTP, DB, kuyruk, workflow step'leri ve dışa giden HTTP çağrıları için elle kod yazmaya gerek yok. |
| Metrik | Prometheus | `prometheus/client_golang`'ı kendimiz ekleriz: gönderim hızı, kuyruk derinliği, Claude gecikmesi ve token kullanımı. |
| Frontend hataları | Loki | ErrorBoundary hataları `/api/client-errors` endpoint'ine gönderir. |

Stres testinde mesaj başına info logu yazılmaz. Mesaj başına olaylar `message_events` tablosunda zaten tutuluyor.

## 9. Docker

- Tek bir multi-stage Dockerfile: `assets` (Node, `npm run build`), `build` (Go, `CGO_ENABLED=0`), `dev` (Go + air) ve `runtime` (alpine, root olmayan kullanıcı, `/up` health check).
- Bu imaj compose'da `app`, `worker` (`queue:work --concurrency=$QUEUE_CONCURRENCY`) ve `scheduler` (`schedule:work`) olarak üç kez çalışır.
- Migration'ları tek seferlik `migrate` servisi (`migrate --force`) çalıştırır; `app`, `worker` ve `scheduler` onun başarıyla bitmesini bekler.
- Yanlarında `postgres`, `grafana`, `loki`, `tempo`, `prometheus` ve `alloy` servisleri var. Portlar host'a `127.0.0.1` üzerinden açılır; port tablosu CLAUDE.md'de.
- **İki mod:**
  - `make up`: yalnızca `compose.yaml`, build edilmiş imaj (prod benzeri).
  - `make dev`: `compose.dev.yaml` override'ı. Go servisleri kaynak bind mount ile air altında çalışır (hot reload), `vite` servisi HMR sunar (5173). `node_modules` konteynerde ayrı volume'dadır; host'unkiyle karışmaz.
  - `make test` da dev konteynerlerinde çalışır; böylece test DB'si compose Postgres'idir ve host'ta `.env` bağlantısı gerekmez.
- **Gizli değerler:** Postgres şifreleri yalnızca `.env`'den gelir (`POSTGRES_PASSWORD`, `POSTGRES_READONLY_PASSWORD`); compose bunlar yoksa başlamaz. Konteynerdeki `DATABASE_URL` bu değerlerden kurulur. `.env` imaja girmez (`.dockerignore`).
- **dbhub rolü:** Postgres volume'u ilk kez oluşturulurken `docker/postgres/initdb/` script'i salt okunur bir rol açar (`default_transaction_read_only`, `SELECT` + default privileges).
- **Observability akışı:**
  - Loglar: Alloy Docker soketinden yalnızca `smart-campaign-composer` compose projesinin konteynerlerini okur. JSON satırlarda `level` ve `service` label olur; `trace_id`, `span_id`, `campaign_id` structured metadata olarak tutulur (label kardinalitesi düşük kalır).
  - Trace'ler: uygulama OTLP/HTTP ile Alloy'a (4318), Alloy Tempo'ya gönderir. Tempo span metriklerini Prometheus'a remote write eder.
  - Grafana anonim Admin'dir (tek kullanıcı, yalnız `127.0.0.1`). Datasource'lar birbirine bağlıdır: Loki `trace_id` → Tempo, Tempo → Loki logları ve Prometheus metrikleri.
  - Saklama: Loki ve Prometheus 7 gün.

## 10. Uygulama sırası

1. docker-compose + observability stack + Dockerfile
2. Migration'lar, modeller, seed (sahte müşteri, olay ve izin verisi), `v_customer_segment`
3. `llm` paketi: arayüz, fake, şemalar, düzeltme döngüsü, `ai_generations`
4. Segment motoru: katalog, doğrulayıcı, derleyici, önizleme
5. İçerik + SMS kodlama + Marka Teması (sohbet ve manuel editör)
6. Workflow Faz 1-3 + onay ekranı + durum geçişleri
7. Gönderim: SendChunk, mock provider, webhook'lar
8. Analitik + Faz 5 özet + dashboard
9. Audit/activity log, metrikler, Grafana dashboard'ları
10. k6 stres testleri, README ve ADR'ler
