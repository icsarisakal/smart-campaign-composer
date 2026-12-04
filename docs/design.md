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
| Frontend | Inertia + React + TypeScript + Tailwind | Laravel Go varsayılanı. Ayrı SPA yok. Grafikler recharts ile, ikonlar `lucide-react`. Görsel dil ve UX kuralları `design-system/smart-campaign-composer/MASTER.md`'de; renkler `resources/css/app.css` içindeki anlamsal token'lardır, ortak parçalar `resources/js/components/ui/`'dadır. |
| Veritabanı | PostgreSQL | |
| Kuyruk | Laravel Go `database` sürücüsü | Redis yok. |
| Kampanya akışı | Laravel Go Workflows | Bölüm 7. |
| AI | Claude API (resmi Go SDK, `anthropic-sdk-go/v2`) | `llm` paketinde bir arayüzün arkasında; testte fake, anahtar yoksa kural tabanlı mock (ADR-0013). Model panelden seçilir. |
| Kimlik ve yetki | Laravel Go `auth` oturumları + kendi `totp` paketi; frontend'de `@casl/react` | Kişi bazlı 11 yetki, rol yok (ADR-0012). E-postalar compose'da Mailpit'e gider. |
| SMS / e-posta | Kendi provider arayüzümüz + mock | Framework'ün `sms` paketi sadece Telnyx'i destekliyor, `mail` paketinde SMTP yok. |
| Audit / activity log | PostgreSQL | Bölüm 8. |
| Observability | Grafana, Loki, Tempo, Prometheus, Alloy | Sentry yok. |
| Stres testi | k6 | Compose servisi değil; `make k6-*` tek seferlik bir `grafana/k6` konteynerini compose ağında çalıştırır, metrikler Prometheus'a yazılır. Toplu gönderim için Claude'suz `campaign:load-test` komutu (`make load-send`). Sonuçlar README'de. |

## 3. Modüller

1. **Kampanya Brief:** Doğal dil girişi. Eksik bilgi varsa netleştirme sorusu sorulur.
2. **AI Orkestrasyon:** Claude'dan yapılandırılmış çıktı (`output_config.format`, JSON Schema) istenir; şema API tarafında garanti edilir. Go tarafında iş kuralları doğrulanır, ihlal varsa Claude'a liste halinde geri gönderilir; en fazla 2 düzeltme (toplam 3 çağrı). Prompt'lar ve şemalar versiyonludur (`plan@v1`); her çağrı token, cache, maliyet ve süreyle `ai_generations`'a yazılır.
   - Tool use yerine yapılandırılmış çıktı: Opus 5.5 ve Sonnet 5.5 zorunlu araç seçimini (`tool_choice: any/tool`) reddediyor; amaç zaten şemalı JSON almak.
   - **Model seçimi panelde** (`/settings/ai`, `settings` tablosu): Opus 5.5, Sonnet 5.5, Haiku 5.5. Her üretim ayarı o an okur; değişiklik bir sonraki çağrıda geçerlidir.
   - Panel bir seçim kaydedene kadar ortamın varsayılanı geçerlidir: `LLM_MODEL` / `LLM_FALLBACK_MODEL` (yoksa Opus + Sonnet yedek). Geliştirmede `compose.dev.yaml` Sonnet + Opus yedek verir.
   - **Yedek model** (varsayılan Sonnet 5.5, kapatılabilir): ret (`refusal`), 429 ya da SDK'nın 2 tekrarına rağmen süren kesinti (5xx/529/bağlantı) olursa istek bir kez yedek modelle denenir; o üretimin kalan denemeleri de yedekle sürer. API'nin sunucu taraflı `fallbacks` özelliği kullanılmadı: Opus 5.5 için izinli hedefler yalnızca `claude-opus-5` / `claude-opus-4-8`, Sonnet 5.5 için `claude-sonnet-5`, Haiku 5.5 için hiç yok (`/v1/models` → `allowed_fallback_models`). Bu yüzden yedek, `llm.Generate` içinde istemci taraflıdır.
   - Sistem prompt'u `cache_control` ile cache'lenir; tarih ve brief gibi değişken içerik kullanıcı mesajında durur.
   - Düşünme (adaptive) her üç modelde varsayılan açık; derinlik adım başına `effort` ile verilir (plan: `medium`).
3. **Müşteri / Kitle Verisi:** Profil, davranış olayları, SMS/e-posta izni (İYS). Seed verisi sahtedir.
4. **Segment Motoru:** AI SQL yazmaz, JSON DSL üretir. DSL izinli alan kataloğuna göre doğrulanır, sonra parametreli SQL'e çevrilir. Çıktısı önizlemedir: kitle büyüklüğü ve örnek kişiler.
5. **İçerik Üretimi:**
   - SMS (`sms` paketi): tam GSM 03.38 alfabesi kontrol edilir. Her karakter GSM-7'deyse 160 (çok parçada 153), değilse UCS-2 ile 70 (67). ü, ö, Ü, Ö, Ç GSM-7'dedir; ş, ğ, ı, İ, ç, Ş, Ğ mesajı UCS-2'ye düşürür. `€ [ ] { } ^ ~ \ |` iki birim sayılır.
     - Ret metni (marka ayarlarından) her mesajın sonuna eklenir; Claude yazmaz. Ret metni dahil **en fazla 2 parça**.
     - Boyut en kötü duruma göre hesaplanır: `{{ad}}` yerine segmentteki en uzun ad; segmentte GSM-7 dışı harfli bir ad varsa UCS-2. `campaign_contents.sms_encoding/sms_parts` bu değerdir; alıcı başına gerçek kodlama gönderimde hesaplanır.
     - Sınır aşılırsa Claude'a karakter sayısı, kodlama ve UCS-2'ye düşüren harfler geri gönderilir.
   - E-posta: Claude HTML yazmaz; yapılandırılmış bloklar yazar (`subject` ≤ 78, `preheader` ≤ 110, `headline` ≤ 90, 1–5 paragraf ≤ 600, `cta {label ≤ 30, url}`). Bloklar `html/template` ile Marka Teması'na yerleştirilir (içerik her zaman kaçışlanır) ve düz metin sürümü üretilir. CTA adresi https ve marka sitesinin alan adında (ya da alt alan adında) olmalıdır.
   - `{{ad}}` kişiselleştirme: tek izinli yer tutucu; SMS'te en fazla bir kez. HTML ve metin `{{ad}}` ile saklanır, gönderimde doldurulur.
   - A/B **opsiyonel**, sadece e-postada, kitle 50/50 bölünür. A fayda, B aciliyet/merak açısıyla yazılır; `AvoidSubject` verilirse B'nin konu satırı A'dan farklı olmak zorundadır.
   - İçerik `content.StoreSMS/StoreEmail` ile yazılır; aynı kanal/varyant yeniden üretilirse `version` artar ve onay `pending`'e döner. İçerik arayüzü 6. adımdaki onay ekranındadır; `content:generate "brief"` komutu plan → segment → içerik zincirini terminalde çalıştırır.
   - 5a · **Marka Teması:** E-posta HTML/CSS şablonu (Go `html/template`). Claude ile sohbet ederek (`theme@v1`) ya da HTML/CSS'i elle düzenleyerek güncellenir; her değişiklik `theme_revisions`'a yeni sürüm olarak yazılır, eski sürüme dönmek de yeni sürüm oluşturur. Önizleme örnek içerikle, `sandbox` iframe içinde.
     - Doğrulama (elle ve sohbet aynı): şablon parse ve render edilmeli; `{{.Preheader}}`, `{{.Headline}}`, paragraflar, `{{.CTALabel}}`, `{{.CTAURL}}`, `{{.UnsubscribeURL}}` görünmeli; script, `on*` olayları, `javascript:`, form/iframe/embed/base, meta refresh ve CSS'te `@import`/`expression`/`</style` yasak.
     - Varsayılan tema bir migration ile gelir (uygulama onsuz e-posta render edemez). Temalar listesinden kopya oluşturulup varsayılan yapılabilir.
   - **Marka ayarları** (`/settings/brand`, `settings.brand`): marka adı, site adresi (CTA alan adı), SMS ret metni (GSM-7 olmak zorunda; değilse her SMS 70 karaktere düşer), abonelikten çıkma adresi.
6. **Onay (insan):** Plan, segment ve içerik ayrı ayrı onaylanır, reddedilir ya da düzeltilir. Tek bir parça geri bildirimle yeniden ürettirilebilir. Elle yapılan düzenleme workflow'dan geçmez: DB güncellenir, version artar, audit log yazılır (Bölüm 8).
7. **Zamanlama & Durum:** Durumlar `Taslak → Planlandı → Gönderildi`, artı `İptal`.
   - Onay verilince kampanya Planlandı olur.
   - Planlandı'da içerik kilitlidir. İçeriği değiştirmek için kampanya Taslağa geri alınır, bu da yeniden onay gerektirir.
   - İptal her aşamada mümkündür. Gönderim başladıktan sonra Taslağa geri alınamaz.
8. **Gönderim Motoru** (`sending`, `delivery`): Kuyruk ve batch'ler, rate limit, retry, idempotency. Gönderim anında izin, kara liste ve frekans kontrolü yapılır. Sağlayıcılar mock'tur. Akış Bölüm 7, Faz 4'te.
   - **Sağlayıcı arayüzü** (`delivery`): `SMSSender.SendSMS` ve `EmailSender.SendEmail` sağlayıcının mesaj ID'sini ya da hata döner. `PermanentError` (geçersiz adres) yalnızca o mesajı `failed` yapar; `TransientError` (429/5xx) job'u tekrar denetir. Sağlayıcı aynı idempotency key'e ilk ID'yi döner, ikinci kez göndermez. Testlerde `delivery.Fake` kayıt tutar ve adres başına hata senaryosu alır.
   - **Mock sağlayıcı:** Gönderimlerin yaklaşık %1'ini kalıcı, %0,2'sini geçici hatayla reddeder (`MOCK_PERMANENT_ERROR_RATE`, `MOCK_TRANSIENT_ERROR_RATE`). Kabul ettiği her mesajın olaylarını gönderim anında planlar ve gecikmeli `delivery.SimulateEvents` job'uyla, HMAC imzalı webhook olarak app'e gönderir (her çalışmada bir olay; sonraki olay için kendini yeniden kuyruğa koyar). Oranlar gönderilen mesajın payıdır, her adım bir öncekine koşulludur (tık teslimata ya da açılmaya, dönüşüm tıka):

     | Olay | SMS | E-posta |
     |---|---|---|
     | delivered (yoksa failed) | %95 | %97 (failed = bounce, %70'i hard) |
     | opened | – | %35 |
     | clicked | %8 | %6 |
     | converted (tutar 150–2.500 TL) | %2 | %1,5 |
     | unsubscribed | %0,5 | %0,3 |

     `MOCK_SMS_EVENTS` / `MOCK_EMAIL_EVENTS` (`delivered=0.95,clicked=0.08` biçimi) oranları, `MOCK_EVENTS=false` olayları kapatır. Worker webhook'a `MOCK_WEBHOOK_URL` ile ulaşır (compose'da `http://app:8000`).
   - **Hız ve parça:** SMS 50/sn, e-posta 100/sn, job başına 1.000 mesaj (`SEND_SMS_PER_SECOND`, `SEND_EMAIL_PER_SECOND`, `SEND_CHUNK_SIZE`). Her chunk tek kanalın mesajlarını alır ve kanalların chunk'ları batch'te sırayla dizilir; böylece iki kanalın sınırı baştan birlikte kullanılır ([ADR-0007](adr/0007-chunked-rate-limited-sending.md)). Hız sınırı bütün worker'lar için ortaktır (`rate.Attempt`, anahtar `provider:<kanal>`, cache'te). Gönderim süresini en çok bu belirler: 1.600 SMS yaklaşık 32 sn.
   - **Webhook'lar** (`POST /api/webhooks/{sms,email}`, `handlers/deliveryevents`): `X-Signature` gövdenin `WEBHOOK_SECRET` ile HMAC-SHA256'sıdır (hex); yanlışsa ya da secret boşsa 401. Gövde `{provider_event_id, provider_message_id, event, occurred_at, data}`. Olay `message_events`'e `provider_event_id` unique olarak yazılır; aynı olay ikinci kez sayılmaz (`duplicate`). Bilinmeyen mesaj 404 döner, sağlayıcı tekrar dener. Etkiler (`sending.Record`, aynı transaction): delivered → mesaj `delivered`; failed → `failed` ve nedeni `error`'a, `data.permanent` ise adres `suppressions`'a (reason `bounce`); unsubscribed → müşterinin o kanaldaki izni `opt_out`, kaynak `form`; converted → tutar `payload`'da (analitik 8. adımda).
9. **Analitik** (`analytics`): Canlı yayın yok. Veri sayfa açılınca ya da yenilenince güncel gelir; hiçbir şey önceden hesaplanmaz, sorgular `messages` ve `message_events`'i okur. Hem dashboard'dan hem kampanya detayından görüntülenir.
   - **Huni** (kanal ve varyant başına): mesaj, atlandı, gönderildi (sağlayıcının kabul ettiği, `provider_msg_id` dolu), iletildi, başarısız; olaylardan tekil mesaj sayısıyla açıldı, tıklandı, dönüşüm, abonelikten çıktı; dönüşüm olaylarının `payload.amount` toplamı gelir (TRY). Oranlar 0–1 arası: iletim gönderilenlere, diğerleri iletilenlere göre. Açılma yalnızca e-postada; toplamın açılma oranı e-postanınkidir.
   - **A/B testi:** e-posta varyantları tık ve dönüşüm oranında iki oranlı z-testiyle karşılaştırılır. Kazanan yalnızca p < 0,05 ve her varyantta en az 100 iletim varsa ilan edilir; aksi halde "henüz belirsiz". Sonuç Claude'a da verilir.
   - **Zaman çizelgesi:** gönderim başlangıcından şimdiye kadarki olaylar, aralık 72 noktaya sığacak en küçük kova (1 dk, 5 dk, 15 dk, 1 sa, 6 sa, 1 gün, 1 hafta) ile `date_bin` üzerinden sayılır; boş kovalar sıfırla doldurulur.
   - **Kampanya sayfası:** gönderim bitince özet kartı, temel oranlar, kanal/varyant hunisi, A/B kartı ve iletim/etkileşim çizgileri gösterilir. Gönderim sürerken yalnızca gönderim paneli var.
   - **Dashboard** (`/dashboard`, ana sayfa): son 7/30/90 günde gönderilen kampanyaların toplamı ve oranları, İstanbul gününe göre günlük gönderim, iletim, tık, dönüşüm ve gelir, kanal karşılaştırması, son 20 kampanyanın toplamları.
   - **Grafikler:** recharts; tek eksen, 2 px çizgiler, tooltip, iki ve daha fazla seride legend. Renkler doğrulanmış kategorik paletin ilk slotları, sabit sırayla (`resources/js/components/charts/format.ts`). Farklı ölçekteki ölçüler (adet ve TL) ayrı grafiklerde.
10. **AI Sonuç Özeti** (`insights`): Ölçüm penceresi (**48 saat**, `SUMMARY_WINDOW`) dolunca ya da kullanıcı "Şimdi özetle" deyince Claude sonuçları yorumlar ve sonraki kampanya için öneri yazar.
    - `summary@v1`: girdi planı, gönderilen içeriği (SMS metni, varyantların konu ve başlığı), huniyi, A/B testini, son 90 günde gönderilen diğer kampanyaların kanal toplamlarını (kıyas) ve pencerenin ne kadarının geçtiğini JSON olarak verir. Çıktı Türkçe: en çok 900 karakterlik özet, 2–4 bulgu (≤ 160), 2–4 öneri (`title` ≤ 80, `detail` ≤ 400, `area`: audience | content | timing | channel | offer | ab_test). Prompt yalnızca verilen rakamların kullanılmasını, kazanan yokken varyant üstünlüğü iddia edilmemesini ve pencere dolmadan yazılan özetin ön değerlendirme olarak belirtilmesini ister.
    - Her özet `campaign_insights`'a yeni satırdır; yazıldığı rakamlar `metrics`'te saklanır. Sağlayıcıya ulaşan mesajı olmayan kampanyaya Claude çağrılmadan sabit bir not yazılır.
    - İlk özet (pencere ya da "Şimdi özetle") workflow'u bitirir. Sonra "Yeniden özetle" kuyruğa `insights.SummarizeCampaign` koyar; ekranda en yeni özet ve öncekiler görünür. Claude yazarken aşama `summarizing`'dir ve sayfa yoklar.

11. **Kullanıcılar ve yetkiler** (`access`, ADR-0012): İlk ziyarette yönetici hesabı oluşturulur (`/setup`). Yönetici kullanıcı ekler; yeni kullanıcıya 72 saat geçerli geçici şifre e-postayla gider ve ilk girişte değiştirmesi istenir. İki adımlı doğrulama (TOTP) isteğe bağlıdır. Yetkiler kişi bazındadır (11 modül yetkisi, rol yok); sunucu her route'ta `access.Requires` ile denetler, frontend CASL ile gizler.

Kapsam dışı: rol tabanlı yetki ve kampanya bazında yetki, kendi kendine şifre sıfırlama, gerçek SMS/e-posta sağlayıcıları, görsel segment builder (JSON düzenleme yeterli), WebSocket/SSE. Başlangıçta kimlik doğrulama da kapsam dışıydı (tek kullanıcı); teslim öncesi eklendi.

## 4. Veri modeli

Oklar yabancı anahtarı gösterir: çocuk tablo → bağlı olduğu tablo (N:1).

**Müşteri verisi**
- `customers`: id, external_id, first_name, last_name, email, phone (E.164), gender, birth_date, city, language, created_at
- `customer_consents` → customers: channel (sms|email), status (opt_in|opt_out), source (iys|form|import), iys_ref, updated_at
- `customer_events` → customers: event_type, properties (jsonb), occurred_at
- `customer_metrics` → customers (PK = FK): total_orders, total_spent, avg_order_value, last_order_at, last_seen_at. Bir job ile hesaplanır.

**Kampanya, segment ve içerik**
- `campaigns` → segments, brand_themes: name, brief, plan (jsonb), status (draft|scheduled|sent|cancelled), channels, ab_test, workflow_run_id, scheduled_at, sending_started_at, sent_at, send_batch_id, last_error
- `segments`: name, definition (jsonb DSL), estimated_size, computed_at
- `campaign_contents` → campaigns: channel, variant (A/B), subject, preheader, body_text, body_html, sms_encoding (gsm7|ucs2), sms_parts, approval (pending|approved|rejected), version
- `brand_themes`: name, html, css, variables (jsonb), is_default
- `theme_revisions` → brand_themes: html, css, source (chat|manual), chat_prompt

**Gönderim ve analitik**
- `messages` → campaigns, campaign_contents, customers: channel, to_address, status (queued|sent|delivered|failed|skipped), idempotency_key (unique), provider_msg_id, attempts, error, sent_at
- `message_events` → messages: type (delivered|opened|clicked|converted|unsubscribed|failed), payload, provider_event_id (unique), occurred_at
- `suppressions` (kara liste): channel, address, reason (bounce|complaint|manual), created_at; (channel, address) unique
- `campaign_stats`: view. message_events'ten kampanya başına sayımları hesaplar.

**AI ve kayıt**
- `ai_generations` → campaigns: step (plan|segment|content|theme|summary), prompt_version, model, request, response, input_tokens, output_tokens, cost_usd, status
- `campaign_insights` → campaigns: summary, highlights (jsonb), recommendations (jsonb), metrics (jsonb, özetin yazıldığı rakamlar), source (window|manual)
- `audit_logs`: entity_type, entity_id, action, actor (user|system|ai), user_id (isteği yapan kullanıcı; FK yok, kullanıcılar silinmez), diff (jsonb). Append-only.
- `users`: name, email, password (bcrypt), is_admin (en fazla bir, kısmi unique index), permissions (jsonb), must_change_password, password_expires_at, two_factor_secret / two_factor_recovery_codes (şifreli), two_factor_confirmed_at, two_factor_last_step, last_login_at, deactivated_at.
- `activity_logs` → campaigns: type, message, properties (jsonb), actor (user|system|ai), created_at. Aylık partition.

**Framework tabloları:** workflow (`workflow_runs`, `workflow_steps`, `workflow_waits`, `workflow_resumes`, `workflow_attributes`) ve kuyruk tabloları.

**Uygulama notları**
- Durum ve tür alanları `Enum` ile yazılır; PostgreSQL'de check constraint olur. Go'da her biri `models/` altında sabitli bir string tipidir.
- `customers.email` ve `customers.phone` boş olabilir; "izinli ama adresi yok" durumu gerçekçidir. Erişilebilirlik = izin + adres.
- `campaigns.channels` jsonb dizidir (`["sms","email"]`). `segment_id` ve `brand_theme_id` taslakta boş olabilir. `workflow_run_id` unique'tir.
- `campaign_contents`: (`campaign_id`, `channel`, `variant`) unique. `brand_themes`: tek bir `is_default` satırına partial unique index izin verir.
- `ai_generations`'a eklenen alanlar: `attempt` (1 = ilk çağrı, sonrası düzeltme denemeleri), `cache_read_tokens`, `cache_write_tokens` ve `latency_ms`. `status`: succeeded | invalid | failed. Yedek modele geçilen denemede iki satır olur: ana modelin `failed` satırı ve yedeğin satırı, aynı `attempt` ile. `request` alanına sistem prompt'u değil konuşma metni ve parametreler yazılır.
- `settings`: panelden değişen uygulama ayarları (`key` + jsonb `value`). İlk anahtar `llm` (`model`, `fallback`).
- `customer_metrics` her müşteri için bir satırdır. `actions.RefreshCustomerMetrics` tek bir `INSERT … SELECT … ON CONFLICT` ile `purchase` olaylarındaki `properties.amount`'tan hesaplar. `jobs.RefreshCustomerMetrics` her gün 03:00 UTC'de çalışır, seeder sonunda da çağrılır.
- **`v_customer_segment`:** customers + customer_metrics + customer_consents. Hesaplanan kolonlar: `age`, `days_since_last_order`, `sms_opt_in` / `email_opt_in` (izin satırı yoksa false), frekans sınırı için `messages`'tan `last_sms_at` / `last_email_at` ve kara liste için `sms_suppressed` / `email_suppressed` (adres `suppressions`'ta mı). Olay koşulları view'dan değil `customer_events`'ten sorgulanır.
  - **Ulaşılabilirlik** önizlemede ve gönderimde aynıdır: izin + adres + kara listede değil (+ frekans sınırının dışında).
- **`campaign_stats`:** Mesaj durumlarından `total_messages`, `queued`, `sent` (sent + delivered), `failed`, `skipped`; `message_events`'ten tekil mesaj sayısıyla `delivered`, `opened`, `clicked`, `converted`, `unsubscribed`.
- **Durum değerleri:** `messages.status` ve `campaigns.stage` check constraint'leri yeni değerler için ham SQL ile değiştirilir. Şema oluşturucunun `Change()`'i kolon tipini de değiştirir; PostgreSQL bunu bir view'ın okuduğu kolonda reddeder (`campaign_stats` → `messages.status`).
- **`audit_logs`:** Uygulama rolü tablonun sahibi olduğu için yetki kaldırmak (REVOKE) koruma sağlamaz; UPDATE, DELETE ve TRUNCATE'i bir trigger reddeder.
- **`activity_logs`:** `created_at` üzerinden aylık RANGE partition, birincil anahtar (`id`, `created_at`). Migration o ayın ve sonraki üç ayın partition'larını, ayrıca bir `DEFAULT` partition'ı açar; böylece yazma hiç başarısız olmaz. `activity.CreatePartitions` job'u her gün 02:00'de bu ay ve sonraki üç ay için eksik partition'ları açar (`create table if not exists`); o ayın satırları zaten default partition'daysa açamaz, uyarı loglar ve satırlar orada kalır.
- View'lar değişirse yeni bir migration'da `create or replace view` ile yeniden tanımlanır.

**Seed verisi** (`database/seeders/customers.go`, `make fresh` / `make seed`)
- Varsayılan 20.000 müşteri (`SEED_CUSTOMERS`), yaklaşık 580 bin olay; faker seed'i sabit (42), her çalıştırma aynı veriyi üretir. Boş veritabanında çalıştırılır.
- İsimler Türkçe karakterlidir (SMS UCS-2 yolunu sınar). E-postalar `@example.com`, telefonlar rastgele `+905…` (SMS sağlayıcısı mock).
- Her müşteri bir persona'ya göre olay üretir: sadık %15, fırsatçı %20, sepeti terk eden %15 (son 14 günde sepete ekleyip almamış), uykuda %20 (90 gündür hareketsiz), yeni %10 (son 30 gün), diğer %20.
- İzinler: SMS ~%70 opt_in / %15 opt_out / %15 kayıt yok; e-posta ~%60 / %20 / %20. Müşterilerin ~%3'ünün telefonu, ~%4'ünün e-postası yok.
- Olaylar seed anına göre son bir yıla yayılır; zamanla eskir, gerekirse `make fresh` ile yenilenir.

## 5. Segment Motoru DTO'ları

- **SegmentFieldCatalogDTO:** Claude'a ve motora verilen izinli alanlar: `field`, `label`, `type`, `operators[]`, `enum_values?`.
- **SegmentDefinitionDTO:** Claude'un ürettiği kural; `segments.definition` alanına yazılır.
  - `version` (1)
  - `channels`: [sms, email] — kampanyanın kullandığı bütün kanallar. Tek `channel` yerine dizi: bir kampanya iki kanalı birlikte kullanabilir; izin ve frekans elemesi kanal başına yapılır.
  - `match`: all | any
  - `conditions[]`: ConditionDTO
  - `events[]`: EventConditionDTO
  - `exclude`: { `no_consent`, `freq_cap_days` } — `no_consent` her zaman true olmalı (İYS); `freq_cap_days` 0–90.
- **ConditionDTO:** `field`, `operator`, `value`. Değerin biçimi alanın tipine göre: sayı, `between` için [alt, üst], enum değeri, `in`/`not_in` için liste, `is` için true/false.
- **EventConditionDTO:** `event_type`, `did`, `within_days` (1–365), `min_count` (`did: false` ise 1), `filters[]` (olayın kendi özellikleri üzerinde ConditionDTO).
- **CustomerSegmentViewDTO:** Motorun değerlendirdiği düzleştirilmiş müşteri. `v_customer_segment` view'ı customers, customer_metrics ve customer_consents'ten üretilir.
- **SegmentPreviewDTO:** Motorun döndürdüğü önizleme.
  - `total_matched`, `reachable` (en az bir kanalda), `reachable_sms`, `reachable_email` (kullanılmayan kanalda null)
  - `excluded_no_consent` (seçilen hiçbir kanalda izin + adres yok), `excluded_freq_cap` (izinli olduğu her kanalda frekans sınırına takılıyor). `reachable + excluded_no_consent + excluded_freq_cap = total_matched`.
  - `sample[]` (10 ulaşılabilir kişi: ad ve soyadın baş harfi, şehir, yaş, metrikler, kanallar; e-posta/telefon yok)
  - `warnings[]` (eşleşme yok, kimseye ulaşılamıyor, kitle < 50, eşleşenlerin %40'ından fazlası izinsiz, müşterilerin yarısından fazlası)
  - Segment kaydı için `segment.Refresh` önizlemeyi çalıştırıp `estimated_size` (ulaşılabilir) ve `computed_at`'i yazar.

**Katalog** (`segment/catalog.go`): `age`, `gender`, `city` (değerler DB'den), `language`, `signup_days_ago`, `total_orders`, `total_spent`, `avg_order_value`, `days_since_last_order`, `last_seen_days_ago`, `has_ordered`. Olaylar: `session_start` (device), `product_view`, `search`, `wishlist_add` (category), `add_to_cart` (category, price), `purchase` (category, amount). Her alanın SQL ifadesi katalogdadır; tanımdan hiçbir zaman sütun adı alınmaz.
- Hiç sipariş vermemiş müşterinin `days_since_last_order` değeri yoktur ve o alanla eşleşmez; "hiç almamış" için `has_ordered: false` kullanılır. Prompt bunu Claude'a da söyler.

Motorun adımları: DSL'i katalogla doğrula, parametreli SQL'e çevir (her değer bağlanır, olay pencereleri ve frekans sınırı uygulama saatine göre hesaplanır), view üzerinde 5 saniyelik `statement_timeout` ile çalıştır, kanal başına izinsizleri ve frekans sınırına takılanları ele.

**AI ile üretim:** `segment@v1` prompt'u ve şeması; katalog sistem prompt'unda (cache'lenir). Doğrulayıcının bulduğu sorunlar düzeltme döngüsüne girer; kanallar istenenlerle birebir aynı olmalıdır.

**Segment Lab** (`/segments/lab`): kitle tarifi → Claude ile tanım → JSON düzenleme → önizleme. 6. adımdaki onay ekranı aynı uçları kullanacak. `segment:generate "tarif" --channels=sms,email` komutu aynı akışı terminalde çalıştırır.

## 6. Durum geçişleri

```
Taslak ──onay──▶ Planlandı ──gönderim biter──▶ Gönderildi
  ▲                 │
  └──geri al────────┘   (yalnızca gönderim başlamadan)
Taslak / Planlandı / gönderim sırası ──▶ İptal
```

## 7. Kampanya workflow'u: `campaigns.lifecycle`

Her kampanya bir workflow run'ıdır (`workflows.CampaignLifecycle`, `StartOnce` anahtarı `campaigns.<id>`). İş durumunu `campaigns.status` (draft/scheduled/sent/cancelled), ekrandaki aşamayı `campaigns.stage` (generating, clarifying, review, scheduled, sending, sent, summarizing, failed, cancelled; `ready_to_send` yalnızca 7. adımdan önce biten eski run'larda kalır) tutar. Parça onayları `campaigns.plan_approval`, `campaigns.segment_approval` ve `campaign_contents.approval`'dadır.

**Komut kanalı:** Tek bir inbox, `campaigns.<id>.commands`. Run başlarken bu token'ı, gönderimin uyandırma token'ı `campaigns.<id>.sent`'i ve erken özet isteği `campaigns.<id>.summarize`'ı claim eder; Claude yazarken gelen komutlar sırasını bekler. Komutlar: `regenerate {part, feedback}`, `approve {scheduled_at}`, `reschedule {scheduled_at}`, `revert`. O fazda anlamı olmayan komut yok sayılır. **İptal** inbox'tan geçmez: handler kampanyayı satır kilidiyle iptal eder ve `workflow.Cancel` çağırır; çalışan step biter, sonra hiçbir step başlamaz.

**Faz 1 · Üretim (Taslak)**
- `plan.<n>` step'i çalışır. Brief eksikse sorular `campaigns.clarifications`'a yeni tur olarak yazılır, aşama `clarifying` olur ve `WaitFor campaigns.<id>.answers.<n>` beklenir. Cevapları handler kaydeder ve token'ı resume eder; plan tüm cevaplarla yeniden üretilir. En fazla 3 tur; sonra run başarısız olur.
- `segment` step'i çalışır (önizleme ve `estimated_size` dahil).
- `content.sms`, `content.email.A` ve `content.email.B` paralel çalışır (`run.Go`). B sadece A/B açıksa çalışır.
- `open review` step'i aşamayı `review` yapar.

**Faz 2 · Onay döngüsü (Taslak, süresiz bekler)**
- `regenerate`: `regenerate.<parça>.<n>` step'i çalışır; handler önce aşamayı `generating` yapar, ekran 2 saniyede bir yoklar (polling; WebSocket yok). Kurala uymayan çıktı ya da ret step'i kalıcı olarak düşürür; run çökmez, `regenerate.<parça>.<n>.failed` step'i hatayı `last_error`'a yazar ve onay ekranı açık kalır.
  - **Plan yeniden üretilirse** (ya da elle düzenlenirse) segment ve içerik otomatik yeniden üretilmez; `segment_stale` / `campaign_contents.stale` ile **"eski plana göre"** işaretlenir ve onayları bekliyor'a döner. Ne zaman yenileneceğine kullanıcı karar verir; eski parça yeniden üretilmeden ya da düzenlenmeden onaylanamaz.
- `approve`: `approve.<n>` step'i satırı kilitler ve hazır olup olmadığını yeniden kontrol eder: plan, segment ve plandaki her kanal/varyant içeriği var, güncel ve onaylı olmalı; segmentte ulaşılabilir kişi olmalı. Eksik varsa komut yok sayılır (handler bunu önceden kontrol edip eksikleri gösterir). Hazırsa `status` scheduled olur ve Faz 3'e geçilir.
- Elle düzenleme workflow'dan geçmez: handler veritabanını günceller, `version` artar, parça onayı bekliyor'a döner. Taslak dışındaki (planlanmış) ya da Claude'un yazdığı bir kampanyada düzenleme reddedilir. Düzenleme eski ve yeni değerle audit log'a yazılır.

**Faz 3 · Planlandı (içerik kilitli)**
- `schedule.window.<n>` step'i `scheduled_at`'e kalan süreyi milisaniye olarak hesaplar (step sonuçları JSON'dan geçer; `time.Duration` kodlanamaz). Ardından inbox bu süre boyunca dinlenir (`NextWithin`).
  - `reschedule`: yeni zaman yazılır, süre yeniden hesaplanır.
  - `revert`: `revert.<n>` step'i satırı `FOR UPDATE` ile kilitler; `sending_started_at` boşsa kampanya Taslak'a döner, `scheduled_at` silinir, bütün onaylar bekliyor'a döner ve Faz 2'ye dönülür. Gönderim başladıysa reddedilir (ekranda hata mesajı).
  - Süre doldu: Faz 4 başlar. 7. adımdan önce `ready to send` step'iyle tamamlanmış run'lar gönderim yapmaz.
- Hemen gönderimde kalan süre 0'dır. Zaman seçimi İstanbul saatiyle yapılır, UTC saklanır.

**Faz 4 · Gönderim** (`sending` paketi)
- `recipients.resolve` step'i (`sending.Start`):
  - Kampanya satırını `FOR UPDATE` ile kilitler. Kampanya artık planlanmış değilse (ör. az önce iptal edildi) run gönderimsiz biter.
  - `sending_started_at`'i yazar ve aşamayı `sending` yapar. "Taslağa geri al" aynı kilidi alır; gönderim başladıysa reddedilir.
  - Mesajları kanal başına tek bir `INSERT … SELECT` ile yazar: segmentin SQL'i ve önizlemeyle aynı ulaşılabilirlik kuralı (izin, adres, kara liste, frekans sınırı). `idempotency_key` = `campaign:customer:channel:variant`; `ON CONFLICT DO NOTHING` sayesinde step tekrar çalışırsa mesajlar ikinci kez yazılmaz.
  - **A/B:** e-posta alıcıları `md5(campaign_id:customer_id)`'nin ilk baytının çift ya da tek olmasına göre 50/50 bölünür. Bölünme deterministiktir; mesaj ilgili varyantın `campaign_contents` satırına bağlanır.
- `send.dispatch` step'i (`sending.Dispatch`): kuyruktaki mesajları kanal başına 1.000'lik `SendChunk` job'larına böler, kanalları sırayla dizer ve `queue.NewBatch(…).AllowFailures().Finally(SendFinished)` ile gönderir; `send_batch_id`'yi kampanyaya yazar. Kampanyanın batch'i zaten varsa yeniden göndermez.
- Bekleme: `send.progress.<n>` step'i batch'in bitip bitmediğine bakar (`queue.FindBatch`). Bitmediyse `campaigns.<id>.sent` inbox'ı 2 dakika dinlenir (`NextWithin`); batch'in `Finally` callback'i bu token'ı `Resume` eder. Callback kaybolsa da run 2 dakikada bir kontrol eder.
- `send.complete` step'i `status = sent`, `stage = sent` ve `sent_at`'i yazar. Faz 5 8. adımda eklenecek.
- **`SendChunk` job'u** (`RetryFor` 1 saat, `MaxErrors` 5, artan bekleme):
  - Önce tek bir UPDATE ile gönderilemeyecek mesajları `skipped` yapar, nedeni `error`'a yazılır: kampanya iptal edildi, izin geri çekildi, adres kara listede, frekans sınırı (başka bir kampanya bu kanalda sınır içinde ulaştıysa).
  - Kalan her mesaj için önce sağlayıcının hız sınırından yer alır: kısa bekleme (0,5 sn'den az, sınırın iki mesaj arası aralığı) job içinde beklenir, daha uzunu `TooManyAttemptsError` olarak döner ve job hız sınırı izin verene kadar kuyruğa geri bırakılır.
  - Mesaj kendi transaction'ında `FOR UPDATE SKIP LOCKED` ile kilitlenir; `queued` değilse atlanır (tekrar çalışan ya da geri bırakılan chunk kaldığı yerden devam eder, iki worker aynı mesajı göndermez). Kampanya iptal edildiyse `skipped` olur.
  - İçerik: `{{ad}}` doldurulur; SMS'e marka ayarındaki ret metni eklenir; e-postanın HTML ve düz metnindeki abonelikten çıkma adresi alıcıya özel, imzalı bir linkle değiştirilir (`?u=<mesaj id>.<hmac>`). E-posta HTML'i onaylanan `body_html`'dir; tema sonradan değişse de aynı kalır.
  - Sonuç: başarılıysa `sent`, `provider_msg_id`, `sent_at`; kalıcı hatada `failed` ve chunk devam eder; geçici hatada `attempts` artar, mesaj `queued` kalır ve chunk sonraki mesajla devam eder; sonunda job hata döner, böylece tekrar deneme yalnızca kalanları gönderir. Art arda 5 geçici hata sağlayıcının çöktüğü sayılır ve chunk hemen durur. (İlk canlı denemede chunk ilk geçici hatada duruyordu; %0,2'lik hata oranında 1.000'lik her chunk bir iki kez takılıp 5 dk'ya varan beklemelere girdi.) Denemeler tükenirse `Failed` chunk'ın kuyruktaki mesajlarını `failed` yapar; batch yine biter.
- **İptal** (`campaigns.Cancel`): satır kilidiyle `cancelled` yapar, kuyruktaki mesajları `skipped` ("kampanya iptal edildi") yapar, sonra `queue.CancelBatch` ile başlamamış chunk'ları durdurur. Çalışan chunk her mesajdan önce kampanyanın durumunu kilitli okur. Handler ayrıca `workflow.Cancel` çağırır.
- **Ekran:** gönderim başlayınca kampanya sayfası kanal başına mesaj durumlarını (kuyrukta, gönderildi, iletildi, başarısız, atlandı) ve olay sayılarını gösterir; `sending` aşamasında 2 saniyede bir yoklar. Gönderim başladıktan sonra yalnızca iptal düğmesi kalır.

**Faz 5 · Sonuç (Gönderildi)**
- `summary.window` step'i `sending_started_at + SUMMARY_WINDOW`'a kalan süreyi milisaniye olarak hesaplar. `campaigns.<id>.summarize` inbox'ı bu süre boyunca dinlenir (`NextWithin`); "Şimdi özetle" (`POST /campaigns/{id}/summaries`) bu token'ı `Resume` eder. Token başta claim edildiği için gönderim sürerken gelen istek de kaybolmaz.
- `summary` step'i rakamları toplar ve Claude'un özetini `campaign_insights`'a yazar (kaynak `window` ya da `manual`); run tamamlanır.
- Kurala uymayan ya da reddedilen özet step'i kalıcı düşürür; `summary.failed` step'i hatayı `last_error`'a yazar, aşama `sent`'e döner ve run yine tamamlanır. Kullanıcı tekrar isteyebilir.
- Run bittikten sonraki istekler (ve 8. adımdan önce biten run'ların kampanyaları) workflow'a değil `insights.SummarizeCampaign` job'una gider; handler önce `Resume` dener, `ResumeNotFound` dönerse job'u kuyruğa koyar.

**Kurallar**
- Workflow kodu her seferinde baştan yeniden oynatılır (replay). Bu yüzden tüm I/O step içinde yapılır, dallanma yalnızca step sonuçlarına ve inbox değerlerine göre olur, step adları benzersizdir.
- Step'ler varsayılan olarak 3 kez denenir; Claude'un 429/503 yanıtlarında `workflow.RetryAfter` kullanılır. Bekleme süresini `llm.RetryAfter(err)` verir (SDK'nın kendi 2 tekrarı ve yedek model denendikten sonra). Kurala uymayan çıktı (düzeltme döngüsü bittikten sonra) ve ret `workflow.Fatal` olur: aynı isteği tekrarlamak aynı maliyetle aynı sonucu verir. Claude step'lerinin zaman aşımı 3 dakika.
- Workflow kalıcı olarak başarısız olursa `Failed` metodu kampanyayı Taslak'ta bırakır, aşamayı `failed` yapar ve `last_error`'ı doldurur. Ekrandaki "Tekrar dene" run'ı başarısız step'ten devam ettirir (`workflow.From(ctx).Retry`).
- `workflow:recover` 5 dakikada bir, `workflow:prune --hours 168` günde bir zamanlanmıştır.

## 8. Log ve observability

| Tür | Nerede | Nasıl |
|---|---|---|
| Audit log | PostgreSQL `audit_logs` | Değişiklikle aynı transaction'da, açık `audit.Record` çağrılarıyla yazılır. Append-only: UPDATE/DELETE/TRUNCATE'i bir trigger reddeder. Ekran: `/audit`. |
| Activity log | PostgreSQL `activity_logs` | Asenkron: süreç başına tamponlanır, 2 saniyelik bir tick ile toplu yazılır (`RunOnShutdown`). Kampanya zaman çizelgesi buradan okunur. |
| Uygulama logları | Loki | `LOG_FORMAT=json` ile stderr'e yazılır, Alloy toplar. Her satırda `trace_id` ve `campaign_id` bulunur. |
| Trace | Tempo | OTLP. HTTP, DB, kuyruk, workflow step'leri ve dışa giden HTTP çağrıları için elle kod yazmaya gerek yok. Tempo span metriklerini Prometheus'a yazar. |
| Metrik | Prometheus | `prometheus/client_golang` (`metrics` paketi). Server `/api/metrics`'te, queue worker compose ağında `METRICS_ADDR` (`:9464`) üzerinde sunar; Prometheus ikisini de çeker. |
| Frontend hataları | Loki | ErrorBoundary ve `window` hataları `/api/client-errors`'a gider, JSON log olarak Loki'ye düşer. |
| Dashboard'lar | Grafana | `observability/grafana/dashboards/` altında dosyadan yüklenir: Gönderim, Claude, Uygulama. |

**Audit log** (`audit` paketi)
- Model olayları yerine açık çağrılar: yazmaların bir kısmı sorgu oluşturucuyla toplu güncellemedir ve olay tetiklemez; ayrıca değişikliği kimin yaptığını (kullanıcı, sistem, Claude) yalnızca çağıran bilir. Her kayıt `entity_type`, `entity_id`, `action`, `actor` ve `diff` taşır; `diff` değişen alanları `{old, new}` olarak ve işlemin bağlamını (parça, geri bildirim) tutar.
- Kaydedilenler: kampanya oluşturma; Claude'un planı, soruları, segmenti, içerikleri ve özeti (`ai`); kullanıcının cevapları, düzenlemeleri (eski ve yeni değerle), onayları, planlama, yeniden planlama, taslağa alma ve iptal (`user`); gönderimin başlaması, bitişi ve hata (`system`); ayarlar (`settings`, entity_id 0, eski ve yeni değer); tema oluşturma, düzenleme (sohbetle yapılan `ai`) ve varsayılan yapma; webhook'tan gelen izin geri çekme (`customer`) ve kara listeye alma (`suppression`). Adres audit'e yazılmaz; ilgili `message_id` yazılır.
- `/audit` sayfası kayıtları 50'şer, varlık ve aktöre göre süzerek, değişikliğin eski ve yeni değeriyle listeler. Kampanya zaman çizelgesi kampanyanın audit kayıtlarına bağlanır.

**Activity log** (`activity` paketi)
- `activity.Log` satırı süreç içindeki tampona koyar; `activity.flush` tick'i 2 saniyede bir tamponu tek bir INSERT ile yazar, süreç kapanırken bir kez daha çalışır. Yazılamayan satırlar tamponun başına döner (en çok 10.000 satır tutulur). Süreç ölürse son 2 saniyenin satırları kaybolabilir; zaman çizelgesi bunu kaldırır, audit log kaldırmaz.
- Tick'ler yalnızca server ve worker'da çalışır; tek seferlik komutlarda ve testlerde satır hemen yazılır.
- Kampanya sayfasında "Geçmiş" en yeni 100 satırı kimin yaptığıyla gösterir.

**Metrikler** (`scc_` öneki)
- Gönderim: `scc_messages_total{channel, result}` (sent, failed, retry, skipped), `scc_provider_send_seconds{channel}`, `scc_send_chunk_seconds`, `scc_send_throttled_total{channel, outcome}` (waited, released).
- Webhook: `scc_webhook_events_total{channel, event, outcome}` (recorded, duplicate, unknown, unauthorized, invalid).
- Claude: `scc_llm_requests_total{step, model, status}`, `scc_llm_request_seconds{step, model}`, `scc_llm_tokens_total{model, kind}`, `scc_llm_cost_usd_total{model}`.
- Veritabanından okunanlar (yalnızca server, 15 saniyelik tick): `scc_queue_jobs{queue, state}` (pending, delayed, reserved), `scc_failed_jobs`, `scc_campaigns{status, stage}`.
- Tarayıcı: `scc_client_errors_total{source}` (boundary, window, promise).
- `/api/metrics` API route'larında: web route'ları her istekte oturum açar, Prometheus'un 15 saniyelik çekmesi oturum tablosunu doldururdu. Port host'a yalnızca app üzerinden ve `127.0.0.1`'de açık; worker'ın portu açılmaz.

**Frontend hataları:** Layout'taki ErrorBoundary sayfa render edilemezse boş sayfa yerine mesaj gösterir ve hatayı component stack'iyle bildirir; `window.onerror` ve yakalanmamış promise reddi de bildirilir. Uç IP başına dakikada 30 rapor kabul eder, alanları kısaltıp `client error` olarak loglar.

Mesaj başına info logu yazılmaz (stres testinde de); mesaj başına olaylar `message_events` tablosunda zaten tutuluyor. Gönderimde yalnızca özetler loglanır: `campaign send dispatched` (mesaj ve chunk sayısı), her chunk için `send chunk finished` (gönderilen, başarısız, atlanan, tekrar denenecek, süre) ve batch bitince `campaign send finished`; hepsinde `campaign_id` var.

## 9. Docker

- Tek bir multi-stage Dockerfile: `assets` (Node, `npm run build`), `build` (Go, `CGO_ENABLED=0`), `dev` (Go + air) ve `runtime` (alpine, root olmayan kullanıcı, `/up` health check).
- Bu imaj compose'da `app`, `worker` (`queue:work --concurrency=$QUEUE_CONCURRENCY`) ve `scheduler` (`schedule:work`) olarak üç kez çalışır.
- Migration'ları ve seed'i tek seferlik `migrate` servisi (`migrate --force --seed`) çalıştırır; müşteri seeder'ı dolu bir veritabanını atlar. `app`, `worker` ve `scheduler` onun başarıyla bitmesini bekler.
- Yanlarında `postgres`, `mailpit` (e-postalar, 8025), `grafana`, `loki`, `tempo`, `prometheus` ve `alloy` servisleri var. Portlar host'a `127.0.0.1` üzerinden açılır; port tablosu CLAUDE.md'de.
- **İki mod:**
  - `make up`: yalnızca `compose.yaml`, build edilmiş imaj (prod benzeri).
  - `make dev`: `compose.dev.yaml` override'ı. Go servisleri kaynak bind mount ile air altında çalışır (hot reload), `vite` servisi HMR sunar (5173). `node_modules` konteynerde ayrı volume'dadır; host'unkiyle karışmaz.
  - `make fresh` dev veritabanını silip migration ve seed'i yeniden çalıştırır; `make seed` yalnızca seed'i çalıştırır.
  - `make test` da dev konteynerlerinde çalışır; böylece test DB'si compose Postgres'idir ve host'ta `.env` bağlantısı gerekmez.
- **Gizli değerler (ADR-0013):** Compose `.env` olmadan da başlar. Postgres şifrelerinin yerel varsayılanları var (port yalnızca `127.0.0.1`'de); `.env`'de verilen değer geçerlidir. Konteynerdeki `DATABASE_URL` bu değerlerden kurulur. `APP_KEY` ve `WEBHOOK_SECRET` `.env`'de boşsa `docker/app/entrypoint.sh` ilk açılışta üretip `app-secrets` volume'una yazar. `ANTHROPIC_API_KEY` yoksa mock Claude (`llm/mock.go`) çalışır. `.env` imaja girmez (`.dockerignore`).
- **dbhub rolü:** Postgres volume'u ilk kez oluşturulurken `docker/postgres/initdb/` script'i salt okunur bir rol açar (`default_transaction_read_only`, `SELECT` + default privileges).
- **Observability akışı:**
  - Loglar: Alloy Docker soketinden yalnızca `smart-campaign-composer` compose projesinin konteynerlerini okur. JSON satırlarda `level` ve `service` label olur; `trace_id`, `span_id`, `campaign_id` structured metadata olarak tutulur (label kardinalitesi düşük kalır).
  - Trace'ler: uygulama OTLP/HTTP ile Alloy'a (4318), Alloy Tempo'ya gönderir. Tempo span metriklerini Prometheus'a remote write eder.
  - Grafana anonim Admin'dir (tek kullanıcı, yalnız `127.0.0.1`). Ana sayfası `overview.json` ("Genel bakış"): kampanya, Claude, sağlık ve giriş güvenliği özeti; diğer dashboard'lar aynı klasörde. Özet sayılar `increase()` yerine sayacın aralık başındaki değerinden farkıyla hesaplanır (extrapolation yok); dashboard'ların topladığı sayaçlar süreç açılırken 0'la yayınlanır (`metrics.startAtZero`). Datasource'lar birbirine bağlıdır: Loki `trace_id` → Tempo, Tempo → Loki logları ve Prometheus metrikleri.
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
