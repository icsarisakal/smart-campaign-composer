@AGENTS.md

# Smart Campaign Composer: Claude Code Kuralları

Bu dosya bu repoda çalışan her Claude Code session'ı (ana session ve subagent'lar) için geçerlidir. `AGENTS.md`, Laravel Go'nun ürettiği genel proje talimatlarıdır; bu dosya onun üstüne projeye özel kuralları ekler. İkisi çelişirse bu dosya geçerlidir.

## Proje özeti

Pazarlamacının doğal dille yazdığı kampanya isteğini Claude API ile hedef segmente ve SMS/e-posta içeriğine dönüştüren, insan onayına sunan, gönderimi yöneten ve sonuçları raporlayan sistem.

- **Backend:** Laravel Go (beta, sürüm `go.mod`'da sabit). Frontend: Inertia + React + TypeScript + Tailwind.
- **Veritabanı:** PostgreSQL. Kuyruk: Laravel Go `database` sürücüsü. Kampanya akışı: Laravel Go Workflows.
- **Observability:** Grafana, Loki, Tempo, Prometheus, Alloy. Stres testi: k6.
- **Tasarım kararları:** `docs/design.md` (modüller, veri modeli, DTO'lar, workflow, log stratejisi, uygulama sırası). Bir işe başlamadan önce ilgili bölümü oku. Bir karar değişirse aynı commit'te bu dokümanı da güncelle.

## 1. Kapsam ve gizlilik (en öncelikli kural)

- Yalnızca bu repo kökünün içinde çalış. Repo dışındaki dosya ve dizinleri okuma, listeleme, arama, kopyalama.
  - Tek istisna Go modül önbelleği (`go env GOMODCACHE`): Laravel Go'nun sürüme özel dokümanı oradadır ve yalnızca okunur.
  - `guard-bash.sh` ve `guard-files.sh` repo dışı yolları engeller, ama bu bir desen eşleştirmesidir. Kural hook yakalamasa da geçerlidir.
- Kullanıcının bilgisayarındaki diğer şirket projeleri hakkında hiçbir bilgi, kod, isim, yapı ya da örnek bu repoya, commit'lere, session'lara veya export'lara girmez. Bu konuyu açma; kullanıcı açsa bile bu repoya bilgi taşıma.
- Gerçek kişi verisi kullanılmaz. Seed ve test verisi her zaman sahte üretilir (factory'ler).
- Gizli değerler (API anahtarları, token'lar, şifreler, DSN'ler) koda, loglara, test çıktılarına ve commit mesajlarına yazılmaz. Sadece `.env` üzerinden okunur; `.env` commit edilmez, `.env.example` placeholder değerlerle güncel tutulur.

## 2. AI session export'ları (`ai-sessions/`)

Her Claude Code session'ı kapandığında hook'lar tarafından otomatik export edilir. Bu işi hook'lar yapar; sen elle export yazmazsın.

```
ai-sessions/
  <session_id>/
    main.txt          # okunabilir konuşma dökümü (maskeli)
    raw.jsonl         # ham transcript (maskeli)
    agents/
      <agent_id>.jsonl   # subagent konuşmaları (maskeli)
      <agent_id>.txt
```

- **Hook'lar:**
  - `SubagentStop` subagent transcript'ini `agents/` altına yazar.
  - `SessionEnd` ana transcript'i yazar (`.claude/hooks/export-session.sh`).
  - `SessionEnd` terminal kapatılınca veya süreç öldürülünce çalışmayabilir. Bu yüzden `SessionStart` hook'u, export'u eksik kalan önceki session'ları tamamlar.
- **Maskeleme** dosya diske yazılmadan önce yapılır. Maskesiz kopya repoya hiçbir zaman yazılmaz. Maskelenenler:
  - API anahtarları ve token'lar (`sk-ant-…`, `Bearer …`, JWT, genel anahtar desenleri)
  - Şifreler ve DSN içindeki kimlik bilgileri
  - E-posta adresleri, telefon numaraları
  - Ad-soyad alanları
- Maskeleme desen tabanlıdır ve eksik kalabilir. Bu yüzden session içinde de gizli değerleri ve kişi verilerini ekrana basmaktan kaçın. Örneğin veritabanından tam müşteri satırı yerine ID ve sayım getir.
- **Ek maskeleme terimleri:** Yerel `.claude/hooks/mask-terms.txt` dosyasındaki her satır export'larda `[REDACTED_TERM]` ile değiştirilir (kişi adları, başka şirket ve proje adları). Bu dosya gitignore'dadır; okuma ve içeriğini anma.
- **Export'lar değiştirilemez:**
  - `ai-sessions/` altındaki hiçbir dosyayı düzenleme, silme, taşıma, yeniden adlandırma. Bash ile de, Edit/Write araçlarıyla da.
  - Dosyalar salt okunur (444) yazılır; guard hook bu dizine yazmayı engeller.
  - Resume edilen bir session yeniden export edilince eski dosyalara dokunulmaz; yeni anlık görüntü `raw.2.jsonl` / `main.2.txt` olarak eklenir. İçerik değişmediyse yeni dosya yazılmaz.
- `ai-sessions/` commit'leri `chore(ai-sessions): add <session_id>` biçiminde, yalnızca kullanıcı istediğinde veya onayladığında atılır.

## 3. Git kuralları

- Küçük ve anlamlı commit'ler at. Format conventional commits, dil İngilizce:
  - `feat(queue): …`, `fix(llm): …`, `test: …`, `docs: …`, `refactor(segment): …`, `chore: …`
- **Her commit derlenir ve testleri geçer.** Commit'ten önce `make test` çalıştır. Kırmızıysa commit atma, önce düzelt.
- **Yasak komutlar:** `rebase`, `squash`, `commit --amend`, `push --force`, `reset --hard`, `filter-branch`.
  - `.claude/hooks/guard-bash.sh` bunları engeller. Hook'u devre dışı bırakmaya, atlatmaya veya gevşetmeye çalışma.
  - Geçmişi yeniden yazmak yerine yeni bir commit ile düzelt (gerekirse `git revert`).
- `main`'e merge ve `push` yalnızca insan onayıyla yapılır. Onay bu konuşmada açıkça verilmedikçe çalıştırma.

## 4. Hook'lar ve güvenlik

- **Hook bir desen eşleştirmesidir, tam koruma değildir.**
  - Yakalamadığı biçimler `.claude/hooks/test-hooks.sh` içinde `gap` satırlarıyla listelidir.
  - Yasak, hook yakalamasa da geçerlidir.
- **Hook engelleme yönünde hata yapar.** Yasak bir komutu ya da `.env` adını yalnızca **anan** zararsız bir komutu da engeller (commit mesajı, arama deseni, heredoc).
  - O durumda Bash yerine Grep/Edit/Write araçlarını kullan ya da ifadeyi değiştir.
  - Hook'u gevşetme.
- **Hook `.env`'i adından tanır.** Adını anmadan içeriğini okuyan komutu göremez. Bu yüzden:
  - Bash'te repo kökünden özyinelemeli arama yapma (`grep -r … .`). Dizin ver ya da Grep aracını kullan.
  - Container ortamını yazdıran komut çalıştırma (`docker compose config`, `printenv`, `env`, `docker inspect` ile env okuma).
- **`.claude/hooks/` altında bir dosyayı değiştirdikten sonra** `.claude/hooks/test-hooks.sh` çalıştır.
  - Host'ta, `bash` ve `jq` ile çalışır.
  - `make test`'in parçası değildir; ayrıca çalıştırılmalı.

## 5. Ortam ve servisler

Tüm servisler Docker Compose ile çalışır. Portlar host'a yalnızca `127.0.0.1` üzerinden açılır; kullanıcı servisleri buradan anlık izler.

| Servis | Adres | Not |
|---|---|---|
| app (web) | http://127.0.0.1:8000 | Laravel Go sunucusu, `/up` health check, metrikler `/api/metrics` |
| vite (dev) | http://127.0.0.1:5173 | Sadece geliştirmede |
| worker | (host'a açık port yok) | `./app queue:work --concurrency=N`; metrikler compose ağında `worker:9464/metrics` |
| scheduler | (port yok) | `./app schedule:work` |
| postgres | 127.0.0.1:5432 | |
| mailpit | http://127.0.0.1:8025 | Uygulamanın gönderdiği e-postalar (geçici şifreler); SMTP 127.0.0.1:1025 |
| grafana | http://127.0.0.1:3000 | Loglar, metrikler, trace'ler tek ekranda |
| prometheus | http://127.0.0.1:9090 | |
| loki | http://127.0.0.1:3100 | |
| tempo | http://127.0.0.1:3200 | |
| alloy | http://127.0.0.1:12345 | UI; OTLP 4317 (gRPC) / 4318 (HTTP) |

- Yeni servis eklerken portunu bu tabloya ekle.
- Uygulama logları JSON formatında stderr'e yazılır (`LOG_FORMAT=json`), Alloy toplar ve Loki'ye gönderir.
- Trace'ler OTLP ile gönderilir (`OTEL_EXPORTER_OTLP_ENDPOINT`).
- k6 stres testleri compose dışından çalıştırılır.

## 6. Veritabanını incelemek: dbhub MCP

- Geliştirme sırasında bir tablonun durumunu, verisini veya ilişkilerini görmek için dbhub MCP'yi kullan.
- **Salt okunur kullanılır:**
  - `dbhub.toml` içinde `readonly = true`, bağlantı ayrı bir read-only veritabanı kullanıcısıyla.
  - Read-only mod bir korkuluktur, yetki sınırı değildir. dbhub ile asla veri yazma veya şema değiştirme. Yazma işleri migration, seeder veya uygulama kodu üzerinden yapılır.
- `dbhub.toml` bağlantı bilgisi içerdiği için commit edilmez (`.gitignore`'da).
- Sorguları dar tut:
  - `LIMIT` kullan, mümkünse sayım ve ID getir.
  - Kişi verisi içeren kolonları (ad, telefon, e-posta) gerekmedikçe seçme. Session export'una girecek her şey bu kurala tabidir.

## 7. Proje haritası

- Kod tabanıyla ilgili bir soruda (bir şey nerede, neyi etkiler, nasıl bağlı) önce şunlara bak:
  - README'deki "Paketler" tablosu,
  - `docs/design.md` (modüller, veri modeli, workflow),
  - `docs/adr/` (kararların gerekçesi).
- Planlamada graphify ile bir kod haritası tutulması kararlaştırılmıştı. Kurulmadı; `graphify-out/` yoktur.
  - Kurulursa yalnızca yerel graphify kullanılır. Hosted MCP'ye (`api.graphify.com`) bağlanılmaz; kod repo dışına çıkmaz.

## 7a. Kimlik ve yetki (ADR-0012)

- **Her yeni web route'u bir yetkiye bağlanır.** `routes/web.go`'da `can(models.X)` grubuna ya da `admin` grubuna eklenir. Yetkisiz route eklenmez.
- **Yeni bir modül yeni bir yetki ister.** Üç yer birlikte güncellenir:
  - `models/permission.go`: sabit, etiket, açıklama.
  - `resources/js/abilities.ts`: `rules` eşlemesi.
  - Gerekirse `access.Home`.
- **Frontend'de gizlemek koruma değildir.** Butonlar `useAppAbility()` ya da `<Can>` ile gizlenir; kontrol her zaman sunucuda da yapılır.
- **Kullanıcı silinmez, pasif yapılır.** `audit_logs` kullanıcı ID'lerini tutar.
- **Geçici şifre ve 2FA secret'ı loglara ya da kuyruğa yazılmaz.** E-posta `mail.Send` ile hemen gönderilir.
- **Feature testleri** `tests.SignedIn(t)` (yönetici) ya da `tests.UserWith(client, yetkiler…)` ile yazılır.

## 7b. Mock Claude (ADR-0013)

- `ANTHROPIC_API_KEY` yoksa `llm/mock.go` her prompt'a kurallara uyan bir cevap döner.
- **Yeni bir prompt eklenirse** mock'a da cevabı eklenir ve `tests/feature/llm_mock_test.go`'da kurallardan geçtiği sınanır.
- Testler mock'u değil `llm.Fake`'i kullanır.

## 8. Laravel Go ile çalışma

- **Laravel Go beta ve senin eğitim verinde yok.** API tahmin etme.
  - Kod yazmadan önce kurulu sürümün dokümanını oku. Konumu: `.agents/skills/writing-laravel-go-apps/scripts/docs-path.sh`.
  - İlgili `.agents/skills/` skill'ini yükle.
- Sürümü yükseltme. `go.mod`'daki Laravel Go sürümü yalnızca kullanıcı onayıyla değişir.
- **Framework bir ihtiyacı karşılamıyorsa** (örneğin SMS sağlayıcı arayüzü, SMTP transport, Prometheus metrikleri):
  - O parçayı kendi paketinde native Go ile yaz. Framework'ü fork'lama.
  - Paketleri işlevine göre adlandır (`sms`, `llm`, `segment`), `util` gibi değil.
- **Dış servisler** (Claude API, SMS, e-posta) bir servis arayüzünün arkasında durur. Testte bu servis fake ile değiştirilir; testler gerçek ağa çıkmaz.
- **Doğrulama:** `make test` en az şunları kapsar:
  - `go build ./...`, `go vet ./...`, `go test ./...`
  - `npm run types:check`, `npm run check`