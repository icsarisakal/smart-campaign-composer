# ADR-0011: Metrikler client_golang ile; worker kendi portunda sunar

- Durum: Kabul edildi
- Tarih: 2026-12-03

## Bağlam

Gönderim hızı, sonuçlar, Claude gecikmesi ve maliyeti, kuyruk derinliği Prometheus'ta izlenmeli. Gönderim metrikleri queue worker'da üretilir ve worker'ın HTTP sunucusu yok. Framework metrik sağlamıyor; trace'ler zaten OTLP ile Tempo'ya gidiyor ve Tempo span metriklerini Prometheus'a yazıyor.

## Karar

- `prometheus/client_golang` ile `metrics` paketi: süreç başına bir registry, `scc_` önekli sayaç, histogram ve gauge'lar.
- Server metrikleri `/api/metrics`'te sunar (API route'ları; web route'ları her istekte oturum açardı). Queue worker bir tick ile bir kez açılan kendi dinleyicisinde (`METRICS_ADDR`, `:9464`) sunar; bu port yalnızca compose ağında.
- Veritabanından okunan gauge'lar (kuyruk derinliği, başarısız işler, aşamaya göre kampanyalar) yalnızca server'da 15 saniyelik bir tick'le güncellenir.
- HTTP RED metrikleri için Tempo span metrikleri kullanılır; ayrıca middleware yazılmadı.

## Değerlendirilen seçenekler

- **OpenTelemetry metrics ile OTLP push:** port açılmaz ama yeni SDK ve Alloy ayarı gerekir.
- **Metrikleri veritabanına yazıp server'dan sunmak:** her olayda ek yazma.

## Sonuçlar

- Prometheus iki hedef çeker: `app:8000/api/metrics` ve `worker:9464/metrics`. Scheduler'ın metriği yok.
- Grafana'da Gönderim, Claude, Uygulama ve Yük testi dashboard'ları dosyadan yüklenir.
