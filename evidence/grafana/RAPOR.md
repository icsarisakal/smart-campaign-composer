# Grafana: tam bir koşunun görüntüleri

Bu klasör, kurulu gelen beş Grafana dashboard'unun gerçek veriyle dolu hallerini gösterir. Görüntüler 4 Aralık 2026'da, temiz bir kopyada (`.env` yok, yani mock Claude ve ücretsiz çağrılar) yaklaşık 15 dakikalık bir koşudan sonra alındı.

## Koşu

`make dev` ile ayağa kalkan stack'te sırasıyla:

1. **Uçtan uca tarayıcı senaryosu** ([`../fresh-install/e2e.mjs`](../fresh-install/e2e.mjs)): ilk kurulum, mock Claude ile brief'ten gönderilen bir A/B kampanyası (5 Claude çağrısı, yaklaşık 7.400 mesaj), kullanıcı ekleme, geçici şifre, zorunlu şifre değişikliği, 2FA ve reddedilen bir tekrar kodu.
2. **Üç yanlış şifre denemesi** (güvenlik panelleri için).
3. **`make load-send`**: bütün müşterilere Claude'suz bir kampanya. 24.976 mesaj, 4 dk 40 sn; SMS 48,6/sn, e-posta 50,4/sn (sınırlar 50 ve 100/sn, ortak).
4. Gönderim sürerken **`make k6-reads`** (20+20+5 sanal kullanıcı, 1 dk, her biri bir kez giriş yapar): kontrollerin %100'ü geçti, hatalı istek yok. p95: dashboard 92 ms, kampanya sayfası 219 ms, segment önizlemesi 129 ms.
5. **`make k6-webhooks RATE=300`**: 24.299 imzalı olay, hata yok, p95 4,3 ms.

## Görüntüler

| Dosya | Dashboard | Ne görülüyor |
|---|---|---|
| `01-genel-bakis.png` | Genel bakış (Grafana'nın ana sayfası) | 32,1K gönderilen mesaj, %95,9 iletim; 5 Claude çağrısı (mock, $0); bekleyen ve başarısız işler, HTTP p95 ve hata oranı; 47 başarılı giriş (k6'nın 45'i dahil), 3 başarısız giriş, 1 başarısız 2FA kodu; hata logu yok |
| `02-gonderim.png` | Gönderim | Kanal başına gönderim hızı ve hız sınırına takılmalar, sağlayıcı ve chunk süreleri, kuyruk derinliği (yaklaşık 25K mesaj kuyruğa girip boşalıyor), webhook olayları, chunk özet logları |
| `03-claude.png` | Claude | Adıma göre çağrılar, süre ve çağrı logları (`model: mock`). Mock token ve maliyet üretmediği için token ve maliyet grafikleri boş. Gerçek API ile alınmış görüntüler [`../claude-api/`](../claude-api/RAPOR.md) altında. |
| `04-uygulama.png` | Uygulama | HTTP trafiği ve p95 (Tempo span metrikleri), aşamaya göre kampanyalar, hata logları, tarayıcı hataları |
| `05-yuk-testi.png` | Yük testi | k6 istekleri, sanal kullanıcılar, istek bazında p95, başarısız istek oranı (0) ve aynı anda uygulamanın gönderim ve webhook hızları |

## Koşunun bulduğu hatalar

1. **Segment Lab, `.env` olmadan 500 veriyordu.** Bu kanıt için yapılan ilk koşuda `k6-reads`'in segment önizlemelerinin hepsi başarısız oldu. Laravel Go `.env` olmadan oturumu çerezde tutuyor; önizleme sonucu çerezi 4 KB'ın üstüne çıkarıyordu. Compose artık `SESSION_DRIVER` ve `CACHE_STORE`'u `.env.example`'daki gibi `database` yapıyor (ADR-0013). Bu klasördeki görüntüler düzeltmeden sonraki koşudan.
2. **Eski dashboard'lar ham sayıyı eksik ya da fazla gösteriyordu.** Gönderim ve Claude dashboard'larındaki "aralık" sayıları `increase()`'in ekstrapolasyonuyla Genel bakış'tan farklıydı (32,8K ve 32,1K). Hepsi aynı hesaba geçirildi: aralık başındaki değerden fark.
3. **Kozmetik sorunlar.**
   - "Başarısız iş" iki süreçten iki ayrı değer gösteriyordu.
   - k6 başarısız istek oranı eksenine %10.000 yazılıyordu.
   - Claude grafiklerinin lejantı hiç kullanılmamış serilerle doluydu.

## Yeniden almak

Stack açıkken ve veri varken:

```sh
docker run --rm --network smart-campaign-composer_default \
  -v "$PWD/evidence/grafana:/out" -w /out mcr.microsoft.com/playwright:v1.65.1-noble \
  sh -c 'npm i --no-save --silent playwright@1.65.1 && node capture.mjs'
```

`RANGE=1h` gibi bir ortam değişkeni zaman aralığını değiştirir (varsayılan 30m).
