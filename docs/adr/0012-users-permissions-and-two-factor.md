# ADR-0012: Kullanıcılar, kişi bazlı yetkiler (CASL) ve isteğe bağlı TOTP

- Durum: Kabul edildi
- Tarih: 2026-12-04
- Önceki karar: ilk planlamada (claude.ai masaüstü oturumu) "bu projede şu an için herhangi bir yetkilendirmeye gerek yok" denmişti; uygulama tek kullanıcılıydı. Teslim öncesi değerlendirme kriterlerinde "veri doğrulama ve kullanıcı izinleri" geçtiği için kullanıcı bu kararı değiştirdi.

## Bağlam

Kullanıcının istediği:

- Uygulamanın önünde bir giriş sayfası olsun. İlk kullanıcı yönetici olsun, diğer kullanıcıları o yönetsin.
- Yeni kullanıcının e-postasına geçici şifre gitsin; ilk girişten sonra değiştirmesi istensin.
- İki adımlı doğrulama (TOTP) isteğe bağlı olsun.
- Yetkilendirme `@casl/react` ile, kişi bazlı yapılsın. Modül sayısı az olduğu için rol gerekmesin.

## Karar

**Kimlik doğrulama.** Laravel Go'nun oturum tabanlı `auth.Session` / `auth.Authenticate` altyapısı kullanılır.

- İlk ziyarette kullanıcı yoksa `/login` kullanıcıyı `/setup`'a gönderir. Setup yöneticiyi oluşturur, bir kullanıcı oluştuktan sonra kapanır.
  - Kontrol ve insert aynı transaction'dadır. `users_single_admin` kısmi unique index'i ikinci bir yöneticiyi reddeder; böylece aynı anda gelen iki setup isteğinden yalnızca biri başarılı olur.
- Girişler e-posta + IP başına dakikada 5 hatalı denemeyle sınırlıdır. Pasif kullanıcı ile yanlış şifre aynı cevabı alır; form hangi hesapların var olduğunu ele vermez.
- Kullanıcılar silinmez, pasif yapılır (`deactivated_at`). `audit_logs` append-only olduğu için kullanıcı ID'leri kayıtta kalmalıdır. Pasif kullanıcının açık oturumu bir sonraki istekte kapanır (`models.Users` sağlayıcısı).

**Geçici şifre.**

- Yönetici kullanıcı eklerken 16 karakterlik rastgele bir şifre üretilir. Karışan karakterler (0/O, 1/l/I) alfabede yoktur.
- Şifre 72 saat geçerlidir ve `must_change_password` işaretlenir. `access.PasswordChanged` middleware'i kullanıcıyı şifresini değiştirene kadar Hesabım sayfasında tutar.
- E-posta **kuyruğa alınmadan** hemen gönderilir. Kuyruğa giden bir e-posta render edilmiş haliyle `jobs` tablosunda dururdu, yani düz metin şifre veritabanına yazılmış olurdu.
- Gönderim başarısız olursa kullanıcı yine oluşturulur ve yöneticiye bildirilir. "Şifreyi sıfırla" yeni bir şifre üretip tekrar gönderir. Şifre hiçbir log'a yazılmaz.
- Laravel Go'da SMTP mailer yok. `mails.SMTP` küçük bir transport'tur. Compose bütün e-postaları Mailpit'e gönderir (`http://127.0.0.1:8025`).

**İki adımlı doğrulama.**

- `totp` paketi RFC 6238'i (SHA-1, 6 hane, 30 sn, ±1 adım) yaklaşık 80 satırda uygular ve RFC 4226 test vektörleriyle sınanır. Bağımlılık eklenmedi.
- Secret ve 8 kurtarma kodu `crypt.Encrypted` ile şifreli saklanır. Kullanılan son adım saklanır; böylece aynı kod ikinci bir girişte kabul edilmez (replay koruması).
- Şifresi doğru giren kullanıcı oturuma alınmaz; oturumda 5 dakika geçerli bir "bekleyen giriş" tutulur.
- Kod doğrulaması, kurtarma kodunun silinmesiyle aynı satır kilidi (`FOR UPDATE`) altında yapılır. Aynı kod aynı anda iki kez gönderilse bile bir kez geçer.
- Yönetici, telefonunu ve kurtarma kodlarını kaybeden bir kullanıcının 2FA'sını kapatabilir.

**Yetkilendirme.**

- `models/permission.go` 11 yetkiyi tanımlar ve kullanıcı başına `users.permissions` (jsonb) listesinde tutulur: `dashboard.view`, `campaigns.view|create|edit|approve|send`, `segments.lab`, `themes.manage`, `settings.brand`, `settings.ai`, `audit.view`. Rol yoktur.
- Yönetici her şeye yetkilidir. Kullanıcı yönetimi yalnızca yöneticinindir.
- **Sunucu esastır.** Her route grubu `access.Requires{Permission}` middleware'iyle korunur; yetkisi olmayan istek 403 alır. Kampanya içinde "onaylama" ile "gönderme" ayrıdır: onaylayan kişi gönderemeyebilir.
- **Frontend CASL ile** gizler. `share` her sayfaya `auth.user` ve `auth.permissions` verir. `resources/js/abilities.ts` bunları `createMongoAbility` ile bir ability'ye çevirir (`campaigns.approve` → `can('approve', 'Campaign')`).
  - `AppLayout` ability'yi `AbilityProvider` ile sağlar.
  - Menü, "Yeni kampanya", onay, düzenleme, planlama ve özet butonları `useAppAbility()` ya da `<Can>` ile gösterilir.
  - Kullanılan sürüm `@casl/react` 7.x'tir. Kullanıcının verdiği v4 dokümanındaki `createContextualCan` artık yok; yerine `AbilityProvider` ve `useAbility` geldi.
- Audit kayıtları, değişikliği yapan oturumdaki kullanıcının ID'sini `user_id`'ye yazar. Workflow adımları ve job'larda kullanıcı yoktur; orada aktör `system`/`ai` olarak kalır.

## Değerlendirilen seçenekler

- **Rol tabanlı yetki (RBAC):** 11 yetki ve tek bir yönetici için roller ek bir tablo ve ekran getirirdi. Kullanıcı "rol bazlıya gerek yok" dedi. İleride gerekirse rol, bir yetki listesinin adlandırılmış hali olarak eklenebilir.
- **Kayıt (sign-up) sayfası ya da seed edilmiş yönetici:** Açık kayıt istenmedi. Seed'e sabit bir yönetici şifresi koymak, repo public olduğu için herkesin bildiği bir şifre demekti. İlk ziyarette setup, kurulumu yapanın şifreyi belirlemesini sağlar. Port yalnızca `127.0.0.1`'e açık olduğu için setup penceresi dışarıdan kullanılamaz.
- **Şifre sıfırlama linki (kendi kendine):** E-posta doğrulama ve token akışı ekler. Yönetici sıfırlaması bu ölçekte yeterli. Kapsam dışı olarak README'de yazıyor.
- **TOTP için kütüphane (`pquerna/otp`):** Doğrulama tarafı yalnızca bir HMAC ve kesme. QR kodu için ise küçük bir kütüphane (`rsc.io/qr`) kullanıldı.
- **CASL kuralları sunucuda üretmek (`packRules`):** Kurallar şart içermediği (alan ya da kayıt bazlı değil) için izin adları yetiyor. Sunucu ile istemcinin aynı listeyi kullanması yeterli.

## Sonuçlar

- `tests/feature/{auth,permissions,users,two_factor}_test.go` setup yarışını, kısıtlamayı, pasif kullanıcıyı, süresi dolan geçici şifreyi, zorunlu şifre değişikliğini, yetki matrisini, e-posta hatasını, 2FA replay ve kurtarma kodlarını sınar.
- `evidence/fresh-install/` temiz kurulumda bu akışın tarayıcıda uçtan uca çalıştığını ekran görüntüleriyle gösterir.
- Mevcut feature testleri `tests.SignedIn` ile yönetici olarak çalışır.
- k6 okuma senaryosu artık bir kullanıcıyla giriş yapar (`LOAD_EMAIL`, `LOAD_PASSWORD`).
- Yetkiler kampanya bazında değil, modül bazındadır: bir kullanıcı ya bütün kampanyaları onaylayabilir ya hiçbirini.
