# Yük testi raporu

- **Tarih:** 2026-12-03, 21:00–21:25 UTC (İstanbul 00:00–00:25, 4 Aralık)
- **Kapsam:** toplu gönderim hattı, okuma sayfaları ve sağlayıcı webhook'ları
- **Ham kanıt:** [`raw/`](raw/) — k6 ve `campaign:load-test` çıktıları olduğu gibi, Prometheus zaman serileri JSON olarak

## Özet

| Senaryo | Sonuç | Eşikler |
|---|---|---|
| Toplu gönderim, ilk sürüm | 24.820 mesaj 6 dk 5 sn'de; e-posta SMS bitene kadar neredeyse hiç gitmedi | – |
| Toplu gönderim, düzeltme sonrası | 24.071 mesaj 4 dk 25 sn'de (%27 daha kısa); SMS 48,6/sn (sınır 50) | – |
| Okumalar, gönderim sürerken | Dashboard p95 193–398 ms, kampanya sayfası 399–634 ms, segment önizlemesi 111–180 ms; 0 hatalı istek | Hepsi geçti |
| Webhook'lar, 300 olay/sn hedef | 24.296 istek, p95 4,0 ms, %100 beklenen cevap | Hepsi geçti |
| Webhook'lar, 1.500 olay/sn hedef | 119.850 istek (ortalama 1.198/sn), p95 4,0 ms, %100 beklenen cevap | Hepsi geçti |

Bulgular:

1. **Düzeltildi:** Chunk'lar mesaj ID sırasıyla kesildiği için ilk chunk'ların hepsi SMS'ti; e-posta hız sınırı boş kaldı. Chunk'lar kanal başına ayrılıp sırayla dizildi (commit `818fb25`, [ADR-0007](../docs/adr/0007-chunked-rate-limited-sending.md)).
2. **Açık:** Bir chunk tek goroutine'de saniyede yaklaşık 25–30 mesaj işliyor. 4 worker goroutine'iyle e-posta 100/sn sınırına ulaşamadı (55/sn). `QUEUE_CONCURRENCY` 6–8 önerilir; denenmedi.
3. **Açık:** Mock sağlayıcının olay job'ları gönderim job'larıyla aynı kuyrukta ve aynı worker'larda çalışıyor. Bekleyen iş sayısı 22.384'e çıktı. Olay simülasyonu ayrı bir kuyruğa alınırsa gönderim bu işlerle yarışmaz.
4. Webhook ucu ölçülen hızlarda darboğaz değil.
5. Sunucu tarafında, 1 dakikalık pencerelerde kampanya sayfasının p95'i 1,95 sn'ye, dashboard'unki 1,68 sn'ye kadar çıktı. k6'nın bütün koşu p95'i ise 0,4–0,6 sn. Analitik okuma anında hesaplandığı için ([ADR-0009](../docs/adr/0009-analytics-on-read.md)) yoğun yazma sırasında kısa sıçramalar oluyor; eşiklerin altında kaldı.

## Ortam

| | |
|---|---|
| Makine | Apple Silicon dizüstü, Docker Desktop |
| Uygulama | `make dev` (air ile derlenmiş Go süreçleri, tek `app`, tek `worker`, tek `scheduler`) |
| Veritabanı | PostgreSQL 18, compose içinde; kuyruk, cache ve oturumlar da burada |
| Veri | 20.000 sahte müşteri, yaklaşık 580 bin olay (`make fresh`); testten önce 3 kampanya |
| Gönderim ayarları | `QUEUE_CONCURRENCY=4`, `SEND_SMS_PER_SECOND=50`, `SEND_EMAIL_PER_SECOND=100`, `SEND_CHUNK_SIZE=1000` |
| Mock sağlayıcı | %1 kalıcı, %0,2 geçici hata; olaylar açık (teslim, açılma, tık, dönüşüm, abonelikten çıkma) |
| k6 | `grafana/k6:2.4.0`, compose ağında tek seferlik konteyner, `experimental-prometheus-rw` çıktısı |

## Senaryolar ve sonuçlar

### 1. Toplu gönderim — ilk sürüm

`make load-send` → Claude'suz bir kampanya hazırlanır (bütün müşteriler, SMS + e-posta, frekans sınırı yok) ve gerçek kuyruk, worker'lar, hız sınırı ve mock sağlayıcıyla gönderilir. Ham çıktı: [`raw/01-load-send-ardisik-chunklar.log`](raw/01-load-send-ardisik-chunklar.log).

| Kanal | Mesaj | Gönderildi | Başarısız | İlk–son gönderim | Hız |
|---|---|---|---|---|---|
| SMS | 13.383 | 13.248 | 614 | 301 sn | 44,0/sn |
| E-posta | 11.437 | 11.333 | 104 | 119 sn | 95,2/sn |

- 24.820 mesajın veritabanına yazılması: 0,556 sn (`INSERT … SELECT`).
- 25 chunk; batch gönderimden 6 dk 5 sn sonra bitti.
- Kuyrukta kalan mesaj sayısı ilk 120 saniyede saniyede yaklaşık 49 azaldı: yalnızca SMS gidiyordu. E-posta chunk'ları SMS chunk'ları bittikten sonra başladı ve 95/sn ile gitti.
- "Başarısız" sayısına gönderimde reddedilenler (yaklaşık %1) ve sonradan gelen teslim hatası webhook'ları birlikte girer.
- Bu sürümün tekrar sayısı sütunu hatalıydı (negatif değer); düzeltmeden sonraki çıktıda doğrudur.

### 2. Toplu gönderim — kanal başına chunk'lar

Aynı komut, chunk'lar kanal başına ayrılıp sırayla dizildikten sonra. Ham çıktı: [`raw/03-load-send-kanal-basina-chunklar.log`](raw/03-load-send-kanal-basina-chunklar.log).

| Kanal | Mesaj | Gönderildi | Başarısız | Atlandı | Tekrar | İlk–son gönderim | Hız |
|---|---|---|---|---|---|---|---|
| SMS | 12.877 | 12.707 | 561 | 35 | 25 | 261 sn | 48,6/sn |
| E-posta | 11.194 | 11.096 | 364 | 12 | 19 | 201 sn | 55,1/sn |

- 24.071 mesajın yazılması: 0,583 sn. Batch 4 dk 25 sn'de bitti (ilk sürümde 6 dk 5 sn).
- SMS sınırına (50/sn) yaklaştı. E-posta baştan SMS ile birlikte gitti ama 55/sn'de kaldı: 4 worker goroutine'i iki SMS ve iki e-posta chunk'ı çalıştırıyor, bir chunk yaklaşık 25–30 mesaj/sn işliyor.
- "Atlandı" (47): ilk yük kampanyasının mock olaylarından gelen abonelikten çıkmalar ve hard bounce'lar, ikinci gönderimde izin ve kara liste kontrolüne takıldı. Bu, gönderim anı kontrolünün beklendiği gibi çalıştığını gösterir.
- Prometheus'ta ([`raw/prometheus/gonderim-hizi.json`](raw/prometheus/gonderim-hizi.json)) 1 dakikalık pencerede en yüksek gönderim hızı SMS için 49,6/sn, e-posta için 98,9/sn. E-postanın 100'e yaklaştığı pencereler SMS chunk'larının bittiği son bölüm.

### 3. Okuma sayfaları — gönderim sürerken

`make k6-reads CAMPAIGN_ID=2 VUS=20`: 20 kullanıcı dashboard'u (7/30/90 gün sırayla), 20 kullanıcı 2. kampanyanın sonuç sayfasını açar, 5 kullanıcı Segment Lab'de önizleme yapar. 1 dakika, her istekten sonra 1–2 sn bekleme. Ham çıktılar: [`raw/02-…`](raw/02-k6-reads-gonderim-1-sirasinda.log) (1. gönderim sırasında), [`raw/04-…`](raw/04-k6-reads-gonderim-2-sirasinda.log) (2. gönderim sırasında).

| Senaryo | Eşik | Koşu 1 p95 | Koşu 2 p95 | Koşu 2 ortalama / medyan |
|---|---|---|---|---|
| Dashboard | < 1,5 sn | 193 ms | 398 ms | 208 / 156 ms |
| Kampanya sonuç sayfası | < 2 sn | 399 ms | 634 ms | 328 / 289 ms |
| Segment önizlemesi | < 5 sn | 111 ms | 180 ms | 54 / 19 ms |
| Hatalı istek | < %1 | %0 (2.657 istek) | %0 (2.332 istek) | – |

- Koşu 2'de veritabanında bir yük kampanyası daha (yaklaşık 25 bin mesaj ve olayları) vardı; sürelerin artışı analitiğin veriyle büyüdüğünü gösterir.
- Koşu 1'de segment önizlemesi kontrolü 145 istekte de başarısız göründü: betik form gönderiminden sonraki yönlendirme için `Referer` göndermiyordu ve dashboard'a dönüyordu. İstekler hatasızdı; betik düzeltildi ve koşu 2'de kontrollerin hepsi geçti.
- Daha önce ölçümü kesilen bir okuma koşusu daha yapıldı; özeti kaydedilmediği için kanıta alınmadı.

### 4. Webhook'lar

`make k6-webhooks RATE=…`: son yük kampanyasının mesajlarına imzalı sağlayıcı olayları. Hız 30 sn'de hedefe çıkar, 1 dk orada kalır, 10 sn'de iner. Olayların %85'i yeni (açılma, tık, dönüşüm), %10'u aynı mesaj ve olay için tekrar (ilk geldiğinde kaydedilir, sonra `duplicate`), %5'i bilinmeyen mesaj (404 beklenir). Ham çıktılar: [`raw/05-…`](raw/05-k6-webhooks-rate-300.log), [`raw/06-…`](raw/06-k6-webhooks-rate-1500.log).

| Hedef | İstek | Ortalama hız | p95 (yeni) | p95 (tekrar) | En uzun | Beklenen cevap | Düşen iterasyon |
|---|---|---|---|---|---|---|---|
| 300/sn | 24.296 | 243/sn | 4,04 ms | 3,87 ms | 178 ms | %100 | 3 |
| 1.500/sn | 119.850 | 1.198/sn | 4,10 ms | 3,93 ms | 292 ms | %100 | 450 |

- Ortalama hız, çıkış ve iniş aşamalarını da içerdiği için hedefin altındadır.
- 1.500/sn'de düşen 450 iterasyon, k6'nın sanal kullanıcı ayırmasından kaynaklanıyor (50'den 180'e çıktı); sunucu hatası yok.
- Uygulama tarafında ([`raw/prometheus/webhook-olaylari.json`](raw/prometheus/webhook-olaylari.json)) son 3 dakikada yaklaşık 142 bin kayıt, 7,4 bin bilinmeyen mesaj ve 1,8 bin tekrar sayıldı. Kayıtlara mock sağlayıcının kendi olayları da dahil.
- Sunucu tarafında webhook ucunun p95'i 1 dakikalık pencerelerde en çok 64 ms ([`raw/prometheus/http-sure-p95.json`](raw/prometheus/http-sure-p95.json)).

### Uygulama metrikleri (test penceresi boyunca)

| Metrik | En yüksek değer (1 dk pencere) | Dosya |
|---|---|---|
| SMS gönderim hızı | 49,6/sn | `gonderim-hizi.json` |
| E-posta gönderim hızı | 98,9/sn | `gonderim-hizi.json` |
| Bekleyen iş | 22.384 | `kuyruk-derinligi.json` |
| Ertelenmiş iş | 4.140 | `kuyruk-derinligi.json` |
| Sağlayıcı çağrısı p95 | ≤ 1 ms (mock) | `saglayici-sure-p95.json` |
| Chunk süresi p95 | 98,6 sn | `chunk-sure-p95.json` |
| Hız sınırında bekleme | e-posta 357/sn, SMS 200/sn | `hiz-siniri.json` |
| Kampanya sayfası p95 (sunucu) | 1,95 sn | `http-sure-p95.json` |
| Dashboard p95 (sunucu) | 1,68 sn | `http-sure-p95.json` |
| Segment önizlemesi p95 (sunucu) | 0,93 sn | `http-sure-p95.json` |

- Bekleyen işlerin çoğu mock sağlayıcının olay job'ları: her gönderilen mesaj için gecikmeli bir job kuyruğa girer ve gecikmesi dolunca gönderim chunk'larıyla aynı worker'ları kullanır.
- Hız sınırında beklemenin yüksek olması beklenen durum: sınırın iki mesaj arası aralığı (SMS 20 ms, e-posta 10 ms) job içinde bekleniyor. Kuyruğa geri bırakma (`released`) hiç olmadı.
- Chunk süresi hız sınırına bağlı; 1.000 mesajlık bir SMS chunk'ı sınırı başka chunk'larla paylaşırken bir buçuk dakikaya kadar sürüyor.

## Öneriler

| Öncelik | Öneri | Gerekçe |
|---|---|---|
| Yüksek | `QUEUE_CONCURRENCY`'yi 6–8 yapıp `make load-send`'i tekrarlamak | E-posta 55/sn'de kaldı; bir chunk 25–30 mesaj/sn işliyor |
| Yüksek | Mock olay job'larını ayrı bir kuyruğa (ve gerekirse ayrı bir worker'a) almak | Bekleyen iş 22 bine çıktı; gönderim chunk'larıyla aynı worker'lar için yarışıyorlar |
| Orta | Kampanya sonuç sayfası ve dashboard için kısa süreli (birkaç saniyelik) cache ya da `message_events (message_id, type)` üzerinde kapsayan indeks | Yoğun yazma sırasında sunucu p95'i 1,7–1,95 sn'ye çıktı |
| Düşük | Hız sınırından toplu yer almak ve mesaj güncellemelerini toplu yazmak | Chunk başına veritabanı gidiş-dönüşünü azaltır; daha yüksek sağlayıcı sınırları için gerekir |
| Düşük | k6 çıktısını `experimental-prometheus-rw`'den OpenTelemetry'ye taşımak | k6 v3'te kalkacağı uyarısı veriliyor; imaj şimdilik 2.4.0'a sabit |

## Ham kanıt

Bütün dosyalar test sırasında üretildi; yalnızca iki değişiklik yapıldı:

1. `make`'in yazdırdığı komut satırındaki webhook secret'ı `WEBHOOK_SECRET=[REDACTED]` ile değiştirildi.
2. Yerel checkout yolu `<repo>` ile değiştirildi.

| Dosya | İçerik |
|---|---|
| `raw/01-load-send-ardisik-chunklar.log` | İlk gönderim: hazırlık, 5 saniyelik ilerleme, kanal tablosu |
| `raw/02-k6-reads-gonderim-1-sirasinda.log` | Okuma testi, ilk gönderim sırasında (tam k6 çıktısı) |
| `raw/03-load-send-kanal-basina-chunklar.log` | Düzeltme sonrası gönderim |
| `raw/04-k6-reads-gonderim-2-sirasinda.log` | Okuma testi, ikinci gönderim sırasında |
| `raw/05-k6-webhooks-rate-300.log` | Webhook testi, 300/sn hedef |
| `raw/06-k6-webhooks-rate-1500.log` | Webhook testi, 1.500/sn hedef |
| `raw/prometheus/*.json` | 21:00–21:25 UTC, 15 sn adımlı `query_range` cevapları; her dosyada sorgu `query` alanında |

Tekrar üretmek için: `make load-send`, gönderim sürerken `make k6-reads CAMPAIGN_ID=<id>`, bittikten sonra `make k6-webhooks RATE=300` ve `RATE=1500`. Ayrıntılar [README](../README.md#yük-testleri).
