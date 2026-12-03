# Mimari karar kayıtları (ADR)

Her kayıt bir kararı, alındığı bağlamı, değerlendirilen seçenekleri ve sonuçlarını anlatır. Ayrıntılar `docs/design.md`'dedir; bir karar değişirse eski kayıt silinmez, yeni bir kayıt onu "yerini aldı" diye işaret eder.

| No | Karar | Durum |
|---|---|---|
| [0001](0001-laravel-go-and-inertia.md) | Backend için Laravel Go (beta), arayüz için Inertia + React | Kabul edildi |
| [0002](0002-structured-output-and-validation-loop.md) | Claude'dan yapılandırılmış çıktı, Go tarafında iş kuralı doğrulaması ve istemci taraflı yedek model | Kabul edildi |
| [0003](0003-segment-dsl-instead-of-sql.md) | Claude SQL yazmaz; izinli alan kataloğuna bağlı bir JSON DSL yazar | Kabul edildi |
| [0004](0004-email-blocks-and-themes.md) | Claude HTML yazmaz; içerik blokları marka temasına yerleştirilir | Kabul edildi |
| [0005](0005-campaign-lifecycle-workflow.md) | Kampanya yaşam döngüsü tek bir kalıcı workflow; komutlar tek bir inbox'tan | Kabul edildi |
| [0006](0006-provider-interface-mock-and-webhooks.md) | Kendi sağlayıcı arayüzümüz, mock sağlayıcı ve HMAC imzalı webhook'lar | Kabul edildi |
| [0007](0007-chunked-rate-limited-sending.md) | Gönderim: kanal başına chunk'lar, ortak hız sınırı, mesaj başına satır kilidi ve idempotency | Kabul edildi |
| [0008](0008-ab-split-and-significance.md) | A/B: kararlı hash ile bölme, z-testiyle kazanan kuralı | Kabul edildi |
| [0009](0009-analytics-on-read.md) | Analitik okuma anında hesaplanır; önceden toplanmış tablo yok | Kabul edildi |
| [0010](0010-explicit-audit-and-buffered-activity.md) | Audit log açık çağrılarla ve aynı transaction'da; activity log tamponlu | Kabul edildi |
| [0011](0011-metrics-client-golang-worker-port.md) | Metrikler client_golang ile; worker kendi portunda sunar | Kabul edildi |
| [0012](0012-users-permissions-and-two-factor.md) | Kullanıcılar, kişi bazlı yetkiler (CASL) ve isteğe bağlı TOTP | Kabul edildi |
| [0013](0013-runs-without-env-and-api-key.md) | Tek komutla kurulum: varsayılanlar, üretilen gizli değerler, mock Claude | Kabul edildi |
