# Grafana: gerçek Claude API ve k6 ile tam koşu

Bu klasör, kurulu gelen beş Grafana dashboard'unun ve uygulamanın iki sayfasının **gerçek Claude API'siyle** yapılmış tam bir koşudan sonraki halini gösterir. Koşu 4 Aralık 2026'da, geliştirme ortamında (`make dev`) yapıldı ve yaklaşık 13 dakika sürdü. Claude modeli Sonnet 5.5'ti, yani geliştirme varsayılanı. Aynı koşunun mock Claude'la yapılmış hali [`../grafana/`](../grafana/RAPOR.md) altında.

## Koşu

1. **Uçtan uca tarayıcı senaryosu** ([`../fresh-install/e2e.mjs`](../fresh-install/e2e.mjs)):
   - İlk kurulum.
   - Gerçek Claude ile brief'ten plan, segment, SMS ve iki e-posta varyantı yazılan bir A/B kampanyası: onay, planlama, yaklaşık 7.400 mesajlık gönderim.
   - Kullanıcı ekleme, geçici şifre, zorunlu şifre değişikliği, 2FA ve reddedilen bir tekrar kodu.
2. **Üç yanlış şifre denemesi.**
3. **Ek gerçek Claude çağrıları:** gönderilen kampanyanın sonuç özeti ("Şimdi özetle"), bir Segment Lab taslağı, bir tema sohbeti.
4. **`make load-send`:** Claude'suz yük kampanyası. 24.939 mesaj, 4 dk 40 sn; SMS 48,8/sn, e-posta 54,3/sn.
5. **Gönderim sürerken `make k6-reads`:** 20+20+5 sanal kullanıcı, 1 dk, her biri bir kez giriş yapar. Kontrollerin %100'ü geçti, hatalı istek yok. p95: dashboard 112 ms, kampanya sayfası 194 ms, segment önizlemesi 90 ms.
6. **`make k6-webhooks RATE=300`:** 24.300 imzalı olay, hata yok, p95 3,9 ms.

## Claude çağrıları

Her çağrı Loki'deki `LLM call finished` logundan alındı. Hepsi ilk denemede kurallara uydu, yani düzeltme gerekmedi.

| Saat (UTC) | Prompt | Çıktı token | Süre | Maliyet (USD) |
|---|---|---|---|---|
| 13:22:00 | `plan@v1` | 547 | 5,5 sn | 0,0100 |
| 13:22:02 | `segment@v1` | 85 | 2,1 sn | 0,0119 |
| 13:22:06 | `content.email@v1` (A) | 356 | 3,5 sn | 0,0070 |
| 13:22:07 | `content.email@v1` (B) | 397 | 4,5 sn | 0,0074 |
| 13:22:10 | `content.sms@v1` | 926 | 7,3 sn | 0,0122 |
| 13:24:35 | `segment@v1` (Segment Lab) | 204 | 2,8 sn | 0,0026 |
| 13:24:44 | `theme@v1` (tema sohbeti) | 1.412 | 9,0 sn | 0,0188 |
| 13:24:45 | `summary@v1` (sonuç özeti) | 1.132 | 10,2 sn | 0,0198 |
| | **Toplam** (8 çağrı, 26,1K token) | | | **0,0897** |

Sistem prompt'ları cache'leniyor. Bu yüzden girdi token sayıları düşük görünüyor; cache'e yazılan token'lar Claude dashboard'unda ayrı gösteriliyor. Bir kampanyanın tamamı (plan, segment, SMS ve iki e-posta) Sonnet 5.5 ile yaklaşık $0,05 tuttu; bu, README'deki maliyet tahminini doğruluyor.

## Görüntüler

| Dosya | Ne görülüyor |
|---|---|
| `01-genel-bakis.png` | Genel bakış (Grafana'nın ana sayfası). 32,2K gönderilen mesaj, %95,8 iletim. 8 Claude çağrısı, 0 hatalı çıktı, $0,0897, p95 13 sn. 48 başarılı giriş (k6'nın 45'i dahil), 3 başarısız giriş, 1 başarısız 2FA kodu. Hata logu yok. |
| `02-gonderim.png` | Kanal başına gönderim hızı ve hız sınırı, sağlayıcı ve chunk süreleri, kuyruk derinliği, webhook olayları, chunk özetleri |
| `03-claude.png` | Claude: adıma göre çağrılar, adım başına p50/p95 süre, token (cache yazma, girdi, çıktı), saatlik maliyet ve çağrı logları |
| `04-uygulama.png` | HTTP trafiği ve p95, aşamaya göre kampanyalar, hata logları, tarayıcı hataları |
| `05-yuk-testi.png` | k6 istekleri, sanal kullanıcılar, istek bazında p95, başarısız istek oranı (0), aynı anda uygulamanın gönderim ve webhook hızları |
| `06-uygulama-ai-ayarlari.png` | Uygulamanın AI ayarları: seçili model ve son 30 günün tablosu (claude-sonnet-5-5, 8 çağrı, $0,0897) |
| `07-uygulama-kampanya-ai-cagrilari.png` | Gerçek Claude ile yazılmış kampanya: plan, segment, SMS ve A/B e-postaları, gönderim sonuçları, Claude'un sonuç özeti ve önerileri, açılmış "AI çağrıları" tablosu |

## Yeniden yapmak

`ANTHROPIC_API_KEY` tanımlı bir ortamda `make dev` çalıştırılır. Kampanyayı tarayıcıdan oluşturup yük testlerini [README'deki adımlarla](../../README.md#yük-testleri) çalıştırdıktan sonra Grafana görüntüleri [`../grafana/capture.mjs`](../grafana/capture.mjs) ile alınır.
