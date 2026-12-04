# Kararlar (DECISIONS)

Bu dosya projedeki önemli teknik kararları anlatır: ne yapıldı, hangi alternatifler vardı, neden bu yol seçildi. Her kararın kimden çıktığı da işaretlidir:

- **Kullanıcı:** kararı ben verdim ya da AI'a yön verdim.
- **AI önerisi → kabul:** AI seçenekleri sundu, ben önerisini onayladım.
- **AI önerisi → reddedildi:** AI bir şey önerdi, ben farklı karar verdim.
- **AI hatası → düzeltildi:** AI yanlış bir şey söyledi ya da yaptı ve bu yakalandı.

Uzun gerekçeler [docs/adr/](docs/adr/README.md) altındaki 13 ADR'de, tam tasarım [docs/design.md](docs/design.md)'de. Her kararın kaynağı session kaydının kendisidir:

- `D` = claude.ai masaüstü planlama oturumu ([paylaşım linki](https://claude.ai/share/463d9a54-ab41-4437-ad1a-ab05de10153b)).
- Diğerleri `ai-sessions/<id>/main.txt` ve UTC saatidir.

## Çalışma biçimi

1. **Önce masaüstünde planlama (D).** Kod yazılmadan claude.ai'da şunlar konuşuldu:
   - Modül haritası, veri modeli ve DTO'lar.
   - Kampanya workflow'u ve teknik altyapı.
   - Claude Code oturumları için kurallar.
   - Çıktılar: `docs/design.md`, `CLAUDE.md` ve hook'lar. Hook'lar o oturumda yazılıp 131 testle denendi.
2. **Claude Code'da adım adım uygulama.** Her adımda önce plan istedim; AI açık soruları listeledi, kararı ben verdim, sonra kod yazıldı (5ba488df, 16:23 ve her adımın başı). Bağlam dolunca plan bir dosyaya yazıldı ve yeni oturumda devam edildi (STEP-7-PLAN.md, 18:36; sonra silindi).
3. **Kurallar hook'larla zorlandı.**
   - Geçmişi yeniden yazmak (rebase, squash, amend, force push) yasak.
   - `.env` okunmaz, repo dışına çıkılmaz.
   - Oturumlar maskelenip `ai-sessions/`'a otomatik export edilir.
   - Bu oturumda AI'ın commit, `.env` içeriği ve repo dışı yol denemeleri birkaç kez hook ya da izin denetimi tarafından durduruldu; kayıtlarda görünür.
4. **Doğrulama.** Her commit `make test`'ten geçti. Gönderim canlı denendi. Yük testleri ölçüldü. Teslimden önce temiz bir kopya `.env` olmadan tarayıcıda uçtan uca denendi.

## Ürün kapsamı

| Karar | Alternatifler | Neden | Kimden | Kaynak |
|---|---|---|---|---|
| Planlanan 10 modülün hepsi yapılacak: brief, AI orkestrasyonu, kitle verisi, segment, içerik, onay, zamanlama, gönderim, analitik, AI özeti | Çekirdek akışla sınırlı kalmak | Case dokümanındaki akış uçtan uca istendi | Kullanıcı | D, "Açık soru cevapları" |
| Canlı takip için WebSocket yok, 2 saniyelik polling | WebSocket/SSE | "Sayfayı yenilediğinde ya da girdiğinde güncel veri olması yeterli" | Kullanıcı | D; 5ba488df 18:09 |
| Marka teması: Claude ile sohbet ederek ya da elle HTML/CSS ile düzenlenir, her e-posta bu temaya oturur | Claude'un her e-postayı serbest HTML yazması | Marka tutarlılığı, güvenli çıktı | Kullanıcı (fikir), AI (blok + tema tasarımı) | D; ADR-0004 |
| Durumlar: Taslak, Planlandı, Gönderildi, İptal. Planlanan kampanyada içerik kilitli; değiştirmek için taslağa geri alınır ve yeniden onay gerekir | Planlıyken düzenleme | "Gönderim sırasında değişiklik denenirse beklenmedik durum olur" | Kullanıcı | D, workflow sayfası |
| Onay beklerken zaman aşımı yok | Süre sonunda iptal | Taslak süresiz bekleyebilir | Kullanıcı | D |
| A/B yalnızca e-postada ve isteğe bağlı; kitle 50/50 bölünür | Her kampanyada zorunlu A/B | Kullanıcı isterse A/B | AI önerisi → kullanıcı "isteğe bağlı" diye değiştirdi | D |
| Ölçüm penceresi 48 saat; sonra özet kendiliğinden yazılır | 24 saat ya da yalnızca elle | — | Kullanıcı | D |
| Analitik hem dashboard'da hem kampanya detayında | Yalnızca kampanya sayfası | — | Kullanıcı | D |
| Plan yeniden üretilince segment ve içerik **otomatik yenilenmez**, "eski plana göre" olarak işaretlenir | Otomatik zincirleme yeniden üretim | Ne zaman yenileneceğine pazarlamacı karar versin; istenmeyen Claude maliyeti olmasın | **AI önerisi → reddedildi** | 5ba488df 18:09; ADR-0005 |
| İçerik için ayrı "İçerik Lab" sayfası yok, içerik onay ekranında | Ayrı sayfa | Kapsam | Kullanıcı (kapsam kısıldı) | 5ba488df 17:52 |
| Segment Lab sayfası yapılsın | Yalnızca kampanya içinde segment | Segment motoru kampanyadan bağımsız da denenebilsin | AI önerisi → kabul | 5ba488df 17:38 |
| **Kimlik doğrulama başta kapsam dışıydı, teslim öncesi eklendi.** Detayı aşağıdaki "Teslim öncesi" bölümünde. | Tek kullanıcı | Değerlendirme kriterlerinde "kullanıcı izinleri" geçiyor | Kullanıcı (planlamadaki "yetkilendirmeye gerek yok" kararını değiştirdi) | D; bu oturum; ADR-0012 |

## Teknoloji

| Karar | Alternatifler | Neden | Kimden | Kaynak |
|---|---|---|---|---|
| Backend Go, frontend React | — | Benim kullandığım stack; AI'a dönüşlerimi kolaylaştırır | Kullanıcı | D |
| **Case'te Vue şartı yok**, React ile devam | AI "case dokümanında Vue şartı vardı" dedi | Dokümanda böyle bir şart yoktu | **AI hatası → düzeltildi** | D |
| **Laravel Go (beta)** | Klasik Go (chi + pgx + sqlc + River + goose) B planı olarak bekledi | Workflow'lar kampanya akışına birebir uyuyor; kuyruk Postgres üzerinde. Beta riski: "altta düz Go var, tıkandığımız yerde native yazarız". Laravel Go'yu denemek istedim. | Kullanıcı (AI beta riskini ve B planını ortaya koydu) | D; ADR-0001 |
| Inertia + React (ayrı SPA değil) | React SPA + JSON API | Dockerize etmeyi kolaylaştırır; tek imaj | Kullanıcı | D; ADR-0001 |
| PostgreSQL + Grafana stack (Loki, Tempo, Prometheus, Alloy). Mongo ve Elastic yok. | MongoDB, Elasticsearch/OpenSearch, ClickHouse | Audit, değişiklikle aynı transaction'da Postgres'e yazılır. Loki hafif. Elastic, `docker compose up`'ı birkaç GB RAM'e çıkarırdı. | Kullanıcı sordu, AI'ın fizibilitesi kabul edildi | D |
| **Sentry plandan çıkarıldı** | Self-hosted Sentry (önerimdi), sentry.io | AI, self-hosted'ın 16 GB RAM ve onlarca konteyner istediğini ve stres testini bozacağını gösterdi. Önce cloud'a, sonra tamamen çıkarmaya karar verdim. Hata takibi Loki ve `/api/client-errors` ile yapılıyor. | Kullanıcı (AI'ın maliyet analizine göre) | D |
| Her şey konteynerde (`compose.dev.yaml`, air + vite) | Uygulamayı host'ta çalıştırmak | Loglar Loki'ye gider; host'ta Go/Node gerekmez | AI önerisi → kabul | 5ba488df 16:29 |
| Grafana anonim Admin | Şifreli admin | Yerel ve tek kullanıcılı gözlem aracı | AI önerisi → kabul | 5ba488df 16:29 |
| Grafikler için **Recharts** | Bağımlılık eklemeden elle SVG bileşenleri | — | **AI önerisi → reddedildi** | ad60f7fe 19:44 |
| k6 tek seferlik Docker konteynerinde; üç senaryo (webhook, toplu gönderim, okuma) | k6'yı host'a kurmak; compose servisi | Yük üreten araç, ölçülen sistemle aynı kaynakları paylaşmasın | AI önerisi → kabul, senaryoların üçü de seçildi | ad60f7fe 21:00 |
| Metrikler `client_golang` ile; worker kendi portunda (`:9464`) | OTLP ile push | — | AI önerisi → kabul | ad60f7fe 20:27; ADR-0011 |
| Panel teması: açık tema, sol sidebar, UX değerlendirmesindeki 14 maddenin hepsi | Koyu glassmorphism (skill'in önerisi), üst menü | Skill'in önerisi landing page desenine göreydi; AI bunu onay paneli için eledi | Kullanıcı | fb5a56b6 22:00 |
| UI skill dosyaları (`.claude/skills/`) **repoya konur** | AI: gitignore'a alıp README'de kurulumu anlatmak | "Başkasının da projeye girip aynı şekilde devam edebilmesi için" | **AI önerisi → reddedildi** | fb5a56b6 22:00 |

## AI çıktısının güvenli işlenmesi

| Karar | Alternatifler | Neden | Kimden | Kaynak |
|---|---|---|---|---|
| Claude'dan yapılandırılmış çıktı (JSON şema) alınır. İş kuralı ihlali Claude'a geri gönderilir (en çok 3 deneme). Her çağrı `ai_generations`'a yazılır. | Serbest metin + regex ile ayrıştırma | Çıktı her zaman doğrulanmış bir DTO'dur; ihlaller ve maliyet görünür | AI tasarımı → kabul | ADR-0002 |
| Model panelden seçilir (Opus/Sonnet/Haiku); yedek model Sonnet | API'nin sunucu taraflı `fallbacks` seçeneği | O seçenek bu modellerde yoktu; yedek istemci tarafında yazıldı | Kullanıcı (seçim ve yedek), AI (uygulama) | 5ba488df 17:18; ADR-0002 |
| Geliştirmede varsayılan model Sonnet | Opus | Maliyet | Kullanıcı | 5ba488df 17:33 |
| **Claude SQL yazmaz.** İzinli alan kataloğuna bağlı bir JSON DSL yazar; doğrulanır ve parametreli SQL'e çevrilir. Çok kanallı (`channels[]`). "Hiç sipariş vermemiş" için `has_ordered:false`. | Claude'un SQL yazması; tek kanal | SQL injection ve veri sızıntısı riski yok; alan izinleri merkezde | AI tasarımı + kullanıcının kanal kararı | 5ba488df 17:38; ADR-0003 |
| SMS: tam GSM-7 tablosu, ret metni dahil en çok 2 parça | design.md'deki "her Türkçe harf mesajı 70 karaktere düşürür" kuralı | ü/ö/Ç GSM-7'de var. Tasarım dokümanındaki kural düzeltildi. | Kullanıcı | 5ba488df 17:52 |
| E-posta: Claude içerik blokları yazar, bloklar marka temasına yerleşir. Tema doğrulayıcısı script, form ve event handler'ı reddeder. | Claude'un tam HTML yazması | Güvenli ve marka tutarlı | AI önerisi → kabul | 5ba488df 17:52; ADR-0004 |
| **Onaysız gönderim yok.** Plan, segment ve her içerik ayrı onaylanır. | Toplu onay | — | Kullanıcı | D; ADR-0005 |

## Gönderim ve güvenilirlik

| Karar | Alternatifler | Neden | Kimden | Kaynak |
|---|---|---|---|---|
| Kampanya yaşam döngüsü tek bir kalıcı workflow; komutlar tek inbox'tan sırayla işlenir | Durum makinesi + cron | Uyku, worker yeniden başlatması ve deploy sonrası kaldığı yerden devam eder | AI önerisi → kabul | 5ba488df 18:09; ADR-0005 |
| Kendi sağlayıcı arayüzümüz + mock + **HMAC imzalı webhook'lar**; kara liste için `suppressions` | Olayları doğrudan veritabanına yazmak | Webhook yolu (imza, tekrar, bilinmeyen mesaj) da sınanır | AI önerisi → kabul | ad60f7fe 18:40; ADR-0006 |
| Kanal başına 1.000'lik chunk'lar, ortak hız sınırı (SMS 50/sn, e-posta 100/sn), mesaj başına satır kilidi ve idempotency key | Tek job; sağlayıcıya toplu istek | Retry'da çift gönderim olmaz, hız sınırı bütün worker'lar için ortak | AI önerisi → kabul | ad60f7fe 18:40; ADR-0007 |
| A/B için iki oranlı z-testi: p < 0,05 ve varyant başına en az 100 iletim | Ham oran karşılaştırması | Abartılı "kazanan" iddiası olmasın | AI önerisi → kabul | ad60f7fe 19:44; ADR-0008 |
| Audit log açık `audit.Record` çağrılarıyla ve aynı transaction'da; activity log tamponlu | `ListenAtDispatch` model olayları (design.md'nin ilk hali) | Toplu güncellemeler model olayı tetiklemiyor, aktör belli değil | AI önerisi → kabul. Audit 9. adıma ertelendi (**AI'ın "şimdi ekleyelim" önerisi reddedildi**). | 5ba488df 18:09; ad60f7fe 20:27; ADR-0010 |

## Doğrulamanın bulduğu hatalar

| Ne oldu | Nasıl bulundu | Düzeltme | Kaynak |
|---|---|---|---|
| Geçici sağlayıcı hatasında chunk duruyordu; gönderim 8,5 dakika sürdü | İstediğim canlı gönderim denemesinde | Düzeltme ikinci canlı denemeyle doğrulandı: 44 saniye | ad60f7fe 19:25, 19:39; a719c96 |
| İlk chunk'ların hepsi SMS'ti; e-posta kapasitesi boş kalıyordu | Yük testi ölçümünde | Chunk'lar kanal başına sırayla dizildi; 6 dk 5 sn'den 4 dk 25 sn'ye indi | ad60f7fe 21:22; 818fb25 |
| Dashboard açılmıyordu | Kendi gözle kontrolümde | Vite izleyicisi yeni klasörü görmüyordu (README'de bilinen sınır) | ad60f7fe 20:15 |
| **AI hatası:** bazı commit'ler tek başına derlenmiyordu ya da `make test` koşulmadan atılmıştı (97a9e2c; 49dbe9f, 39c7dff, ad5c296; 6f5b3ab) | AI kendisi bildirdi | Geçmiş yeniden yazılmadı (kuralım), ileri düzeltme commit'i atıldı (7d861ad). AI sonraki commit'leri ayrı bir worktree'de `go vet` ile denetledi. | 5ba488df 17:47, 18:25; ad60f7fe 21:22 |
| `git rebase main` isteğim | AI, proje kuralını hatırlatarak reddetti | Rebase yapılmadı | c4dcc826 16:22 |
| **Teslim öncesi:** temiz kurulumda kampanya sayfası boş açılıyordu. Sayfa, yetki hook'unu layout'taki provider'dan önce çağırıyordu. | Temiz kopyada tarayıcıyla uçtan uca deneme | Yetki, sayfanın kendi prop'larından kurulur hale getirildi | bu oturum |
| **Teslim öncesi:** `docker compose up` ile (APP_ENV production) mock sağlayıcının webhook'ları ve Prometheus 400 alıyordu (`TrustHosts`) | Aynı deneme: "iletildi" sayıları 0'da kaldı | `TRUSTED_HOSTS` ile servis adı eklendi | bu oturum; ADR-0013 |
| **Teslim öncesi:** Grafana özetleri gönderilen mesajı eksik, iletim oranını %111 gösteriyordu | Genel bakış dashboard'u temiz kurulumda denenirken | `increase()` yarıda başlayan bir sayacın ilk patlamasını kaçırıyordu; sayaçlar süreç açılırken 0'la yayınlanıyor, özetler aralık başındaki değerden farkla hesaplanıyor | bu oturum |
| **Teslim öncesi:** auth'tan sonra k6 okuma senaryosu login sayfasını ölçüp "geçti" diyordu | k6 sonrası uygulama logunda `GET /dashboard 302` sayısı | k6 her iterasyonda çerezleri siliyordu; çerezler korunuyor, kontrol beklenen sayfa bileşenini arıyor | bu oturum |
| **Teslim öncesi:** `.env` olmadan Segment Lab önizlemesi 500 veriyordu | Grafana kanıtı için temiz kopyada k6 koşusu (segment önizlemelerinin hepsi başarısız) | Laravel Go varsayılanı çerez oturumu; önizleme sonucu 4 KB'ı aşıyordu. Compose `SESSION_DRIVER` ve `CACHE_STORE`'u `.env.example`'daki gibi `database` yapıyor | bu oturum; ADR-0013 |

## Teslim öncesi (2026-12-04)

E-postadaki teslim maddelerine göre yapılan boşluk analizinin ardından:

| Karar | Alternatifler | Neden | Kimden |
|---|---|---|---|
| Session export'larına **elle dokunulmaz**. Export'larda başka projelerden bilgi olup olmadığı raporlanacak, karar bana kalacak. | Export'ları maskeleyip yeniden üretmek | E-posta ham export istiyor; elle düzenleme kuralımı bozar | Kullanıcı |
| **Tek komutla kurulum:** compose varsayılanları, ilk açılışta rastgele üretilen `APP_KEY`/`WEBHOOK_SECRET`, otomatik ve tekrar çalışabilir seed, anahtar yoksa mock Claude | Gizli değerleri compose'a sabit yazmak; kayıtlı cevapları oynatmak | Repo public: sabit secret herkesçe bilinir. Kural tabanlı mock her brief'e geçerli cevap üretir. | Kullanıcı (hedef), AI (tasarım) — ADR-0013 |
| **Giriş sayfası; ilk kullanıcı yönetici, kullanıcıları o yönetir; yeni kullanıcıya e-postayla geçici şifre; ilk girişte değiştirme; isteğe bağlı TOTP** | Açık kayıt; seed edilmiş yönetici | — | Kullanıcı — ADR-0012 |
| **Yetkilendirme `@casl/react` ile, kişi bazlı; rol yok** ("modül sayısı az") | RBAC | — | Kullanıcı — ADR-0012 |
| Sunucu her route'ta yetkiyi kontrol eder; CASL yalnızca arayüzde gizler | Yalnızca frontend kontrolü | Gizlenen buton bir endpoint'i korumaz | AI |
| İlk yönetici setup sayfasıyla oluşur; tek yönetici kısmi unique index'le garanti edilir | Seed'e sabit yönetici şifresi | Public repoda bilinen şifre olmaz; aynı anda gelen iki setup'tan biri kazanır | AI |
| Geçici şifre e-postası kuyruğa alınmadan gönderilir; e-postalar Mailpit'e gider | Kuyruk (retry'lı) | Kuyruktaki e-posta şifreyi `jobs` tablosunda düz metin tutar | AI |
| Kullanıcılar silinmez, pasif yapılır | Silmek | `audit_logs` append-only; kullanıcı ID'leri kayıtta kalmalı | AI |
| TOTP kendi paketimizde (RFC 6238); kullanılan adım saklanır, aynı kod ikinci kez kabul edilmez | `pquerna/otp` | Tek HMAC; replay korumasını kendimiz eklemek kolay | AI |
| Kullanıcının verdiği CASL v4 dokümanı yerine güncel `@casl/react` 7.x (`AbilityProvider`, `useAbility`) | v4 | v4'teki `createContextualCan` 7.x'te yok | AI (sürüm farkını derleme hatası gösterdi) |
| Gerçek API kanıtı uygulamanın kendi ekranlarından ve Loki'den, tarayıcı ekran görüntüsüyle alındı | — | Kanıtsız iddia doğrulanamaz | Kullanıcı (istek), AI (yöntem: compose ağında Playwright konteyneri) |
| Commit'ler hazırlanır, push edilmez | — | — | Kullanıcı |
