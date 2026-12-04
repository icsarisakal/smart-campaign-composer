# ADR-0013: Tek komutla kurulum: `.env` ve API anahtarı olmadan çalışmak

- Durum: Kabul edildi
- Tarih: 2026-12-04

## Bağlam

Teslim şartları:

- Proje `docker compose up` ile tek komutla kurulmalı; seed verisi ve mock sağlayıcı dahil.
- `make test` yalnızca Docker kuruluyken ve API anahtarı olmadan çalışmalı.

Önceki durumda bunların hiçbiri sağlanmıyordu:

- `compose.yaml` `.env`'de `POSTGRES_PASSWORD` olmadan başlamıyordu (`:?` interpolasyonu). Aynı nedenle `make test` de çalışmıyordu.
- Seed ayrı bir komuttu (`make fresh`).
- API anahtarı yokken Claude yerine boş bir fake devreye giriyordu ve her çağrı hata veriyordu. Uygulamanın ana akışı ilk adımda duruyordu.
- `WEBHOOK_SECRET` boşken mock sağlayıcının olayları reddediliyordu.
- Ayrıca `APP_ENV` verilmeyince uygulama `production` çalışıyor. Production'da Laravel Go yalnızca `APP_URL` host'una cevap veriyor. Mock sağlayıcının webhook'ları ve Prometheus uygulamaya servis adıyla (`app:8000`) geldiği için 400 alıyordu. Bunu temiz kurulumdaki uçtan uca deneme ortaya çıkardı.

## Karar

- **Varsayılanlar:** Compose'daki her değerin bir varsayılanı var; `.env` varsa onunkiler geçerli. Postgres şifreleri yereldir (`campaign-local`); port yalnızca `127.0.0.1`'e açık.
- **Üretilen gizli değerler:** `APP_KEY` ve `WEBHOOK_SECRET` repoya yazılmaz.
  - `docker/app/entrypoint.sh` bunları ilk açılışta rastgele üretir ve `app-secrets` volume'unda saklar.
  - `migrate` servisi önce çalıştığı için değerleri bir kez o yazar; `app`, `worker` ve `scheduler` aynı dosyayı okur.
  - `.env`'de bir değer varsa ona dokunulmaz.
- **Seed:** `migrate --force --seed` her açılışta çalışır. Müşteri seeder'ı içinde müşteri olan bir veritabanını atlar, yani tekrar çalışması zararsızdır.
- **Mock Claude:** Anahtar yoksa (ya da `LLM_DRIVER=mock` ise) `llm.Mock` devreye girer.
  - Her prompt'a (`plan`, `segment`, `content.sms`, `content.email`, `theme`, `summary`) istekten türetilen, şemaya ve iş kurallarına uyan bir cevap döner. Brief'teki şehir, kanal, indirim, A/B isteği ve hafta sonu; katalogdaki şehirler; onaylı plan kullanılır.
  - Cevaplar Claude'unkilerle aynı yoldan geçer: şema decode, iş kuralları, düzeltme döngüsü ve `ai_generations` kaydı (`model = "mock"`, maliyet 0).
  - Arayüz üstte "Mock Claude modu" uyarısı gösterir.
  - Testler mock'u değil, cevapları elle sıralanan `llm.Fake`'i kullanır; mock'un kendi testleri (`llm_mock_test.go`) çıktının kurallara uyduğunu doğrular.
- **Güvenilen host'lar:** `TrustHosts`, `APP_URL`'in host'u ile `TRUSTED_HOSTS` listesini kabul eder. Compose bu listeye `app`'i koyar.
- **Oturum ve cache:** Laravel Go `.env` olmadan oturumu çerezde, cache'i süreç belleğinde tutar. Segment Lab önizlemesinin sonucu çerezi 4 KB'ın üstüne çıkarıp 500'e yol açıyordu; her süreç hız sınırlarını da ayrı sayardı. Compose `SESSION_DRIVER` ve `CACHE_STORE`'u `.env.example`'daki gibi `database` yapar.
- **E-posta:** Compose içinde her e-posta Mailpit'e gider. Geçici şifreler hiçbir zaman log mailer'ına düşmez.

## Değerlendirilen seçenekler

- **Gizli değerleri compose'a sabit yazmak:** Daha basit, ama repo public. Herkesin bildiği bir `APP_KEY` oturum çerezlerini ve şifreli kolonları (TOTP secret) korumaz.
- **Ayrı bir "init" servisi:** `migrate` zaten ilk çalışan ve sonra çıkan servis olduğu için ikinci bir servise gerek kalmadı.
- **Mock yerine kayıtlı gerçek cevapları oynatmak (record/replay):** Yalnızca kaydedilmiş brief'ler çalışırdı. Kural tabanlı mock her brief'e geçerli bir cevap üretir; içerik kalitesi gerçek Claude'unki değildir ve arayüz bunu açıkça söyler.
- **`TrustHosts`'u tamamen kapatmak:** Host header ile sahte link üretimine karşı koruma kaybolurdu. Yalnızca bilinen servis adı eklendi.

## Sonuçlar

- Temiz bir kopyada `.env` olmadan:
  - `docker compose up -d --build` migrate eder, 20.000 sahte müşteriyi seed eder ve uygulamayı mock Claude + mock sağlayıcıyla açar.
  - `make test` geçer.
  - Bu iki iddia `evidence/fresh-install/RAPOR.md`'de kayıtlıdır.
- `docker compose exec` entrypoint'i atladığı için Makefile'daki `exec` komutları `docker-entrypoint` üzerinden çalışır.
