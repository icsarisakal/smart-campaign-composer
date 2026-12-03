# Gerçek Claude API kullanımının kanıtı

Uygulama geliştirme sırasında gerçek Claude API'siyle çalıştırıldı. Bu klasördeki ekran görüntüleri, o çağrıların kaydını uygulamanın kendi ekranlarından ve Grafana/Loki'den gösterir. Görüntüler 4 Aralık 2026 gecesi, kimlik doğrulama eklenmeden hemen önce, geliştirme ortamından alındı.

## Rakamlar

AI ayarları sayfasındaki "Son 30 gün" tablosu (`ai_generations`):

| Model | Çağrı | Maliyet (USD) |
|---|---|---|
| claude-sonnet-5-5 | 28 | 0,2580 |
| claude-opus-5-5 | 2 | 0,0367 |
| claude-haiku-5-5 | 1 | 0,0004 |

- Opus ve Haiku çağrıları, model seçiminin ve yedek modelin denendiği adım 3'ten.
- Geliştirmede varsayılan model Sonnet 5.5'ti (kullanıcının kararı).

## Görüntüler

| Dosya | Ne gösteriyor |
|---|---|
| `01-ai-settings-usage.png` | Model seçimi ve son 30 günün model bazında çağrı ve maliyet tablosu |
| `02-campaign-2-ai-calls.png` | "İstanbul Hafta Sonu %20 İndirim" kampanyası. Ayrıntıları aşağıda. |
| `03-campaign-3-ai-calls.png` | "Ankara Kış Sezonu Açılışı %15 İndirim" kampanyası ve AI çağrıları |
| `04-audit-claude.png` | Denetim kaydı: Claude'un (`ai`) yazdığı plan, segment, içerik ve özet değişiklikleri |
| `05-grafana-claude-call-logs.png` | Grafana "Claude" dashboard'undaki Loki paneli: her çağrının `LLM call finished` logu (prompt, model, girdi/çıktı token, maliyet, süre, trace ID, job). |

`02-campaign-2-ai-calls.png` şunları gösterir:

- Claude'un yazdığı plan, segment, SMS ve iki e-posta varyantı.
- Gönderim sonuçları ve Claude'un sonuç özeti ile önerileri.
- En altta açılmış "AI çağrıları" tablosu: 7 çağrı, toplam $0,0724.
  - `content.sms@v1` ilk denemede **`invalid`** döndü: mesaj iki parçaya sığmıyordu.
  - Uygulama kural ihlalini Claude'a geri gönderdi ve ikinci deneme **`succeeded`** oldu.
  - Bu, ADR-0002'deki doğrulama ve düzeltme döngüsünün gerçek API'de çalıştığını gösterir.

Claude metrikleri (Prometheus) bu çağrılardan sonra eklendiği için o saatlerin metrik panelleri boş. Kayıt Loki loglarında ve `ai_generations` tablosundadır.

## Nasıl alındı

`capture.mjs`, geliştirme ortamı (`make dev`) açıkken compose ağında bir Playwright konteynerinde çalışır; host'a bir şey kurulmaz:

```sh
docker run --rm --network smart-campaign-composer_default \
  -v "$PWD/evidence/claude-api:/out" -w /out mcr.microsoft.com/playwright:v1.65.1-noble \
  sh -c 'npm i --no-save --silent playwright@1.65.1 && node capture.mjs'
```

Kimlik doğrulama eklendikten sonra script'e `LOGIN_EMAIL` ve `LOGIN_PASSWORD` verilmelidir.

## Session kayıtlarında

- `ai-sessions/5ba488df-…/main.txt`, 2026-12-03 17:18 UTC civarı: kullanıcı canlı API isteğine izin verir ("canlı api isteği yapabilirsin, envye ilgili değeri ekledim"). Adım 3'teki dört model denemesi toplam yaklaşık $0,047 tuttu.
- `ai-sessions/ad60f7fe-…/main.txt`, 19:25 ve 19:39 UTC: gerçek Claude ile üretilen kampanyaların canlı gönderim denemeleri.
- Aynı dosyada 20:04 UTC: canlı özet denemesi (`summary@v1`).
