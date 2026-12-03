# AI oturumları

`ai-sessions/` klasörü, case boyunca AI ile yapılan bütün çalışma oturumlarının kayıtlarını içerir. Kararların hangi oturumda ve kimden çıktığı [DECISIONS.md](../DECISIONS.md)'de, oturum ve saatiyle birlikte yazılıdır.

> Bu dosyanın yeri `ai-sessions/README.md` olmalıydı. Ancak repodaki guard hook'u AI ajanlarının o klasöre yazmasını engelliyor (export'lar değiştirilemesin diye), bu yüzden dosya burada.

## Kullanılan araçlar

| Araç | Ne için | Kayıt |
|---|---|---|
| claude.ai (masaüstü) | Kod yazmadan önceki planlama: modül haritası, veri modeli, workflow, teknoloji seçimi, `CLAUDE.md` ve hook'lar | Paylaşım linki: https://claude.ai/share/463d9a54-ab41-4437-ad1a-ab05de10153b |
| Claude Code (CLI) | Bütün uygulama geliştirmesi | `ai-sessions/` altındaki export'lar |

Claude dışında bir AI aracı (ChatGPT, Gemini, Cursor, Codex vb.) kullanılmadı. Prompt'lar başka bir AI aracına yazdırılmadı.

Panel tasarımında kullanılan [UI UX Pro Max](https://github.com/nextlevelbuilder/ui-ux-pro-max-skill) bir AI aracı değildir. Claude Code'a yüklenen bir skill paketidir (`.claude/skills/`); kullanımı `fb5a56b6` oturumunda görülür.

## Export'lar nasıl alındı

E-posta Claude Code için `/export` çıktısını öneriyor. Bu repoda aynı içerik hook'larla, otomatik ve değiştirilemez biçimde alındı. Kural planlamada konuldu (masaüstü oturumu, "projenin içindeki claude sessionları için kurallar").

- **Hook'lar:**
  - `SessionEnd` ana konuşmayı yazar (`.claude/hooks/export-session.sh`).
  - `SubagentStop` alt ajan konuşmalarını yazar.
  - `SessionStart` export'u eksik kalmış önceki oturumları tamamlar; terminal kapanınca `SessionEnd` çalışmayabiliyor.
- **Dosyalar:** Her oturum `ai-sessions/<session_id>/` altındadır:
  - `raw.jsonl`: Claude Code'un ham transcript'i. Araç çağrıları ve çıktıları dahildir.
  - `main.txt`: Aynı konuşmanın okunur dökümü.
  - `agents/<agent_id>.{jsonl,txt}`: Alt ajan konuşmaları.
- **Maskeleme:** Dosyalar diske yazılmadan önce maskelenir; maskesiz kopya repoya hiç yazılmaz.
  - Desenle maskelenenler: API anahtarları, token'lar, JWT, şifreler, DSN kimlik bilgileri, e-posta adresleri ve telefon numaraları.
  - Yerel bir terim listesindeki kişi ve kurum adları `[REDACTED_TERM]` olur.
  - Konuşmanın kendisi silinmedi, özetlenmedi, yeniden yazılmadı.
- **Değiştirilemezlik:** Dosyalar salt okunur yazılır; guard hook bu klasöre yazmayı engeller. Devam ettirilen bir oturum yeniden export edilince eski dosyalara dokunulmaz, yanına `raw.2.jsonl` / `main.2.txt` eklenir.

Ham transcript'ler Claude Code'un oturuma eklediği sistem metinlerini de içerir. Bunlara bilgisayardaki genel (projeye ait olmayan) Claude Code ayarları da dahildir. Bu metinler, e-postanın ham export isteğine uymak için elle çıkarılmadı.

## Oturumlar

Saatler UTC.

| Oturum | Tarih | Ne yapıldı |
|---|---|---|
| claude.ai masaüstü | 2026-12-03 | Modül haritası ve açık sorular, veri modeli ve DTO'lar, workflow; teknoloji seçimi (React + Go → Laravel Go + Inertia; Postgres + Grafana stack; Sentry'nin çıkarılması); `CLAUDE.md`, hook'lar ve testleri; kurulum |
| `c4dcc826-…` | 2026-12-03 16:22 | Kısa: `git rebase main` isteği; AI kuralı hatırlatıp yapmadı |
| `ac623b19-…` | 2026-12-03 16:22 | Kısa: selamlaşma |
| `5ba488df-…` | 2026-12-03 16:23–18:37 | Uygulama sırasının 1–6. adımları: Docker ve observability, şema ve seed, Claude istemcisi ve plan, segment motoru ve Segment Lab, içerik ve tema, onay ekranı ve workflow. 7. adımın planı. |
| `ad60f7fe-…` | 2026-12-03 18:40–21:29 | 7–10. adımlar: gönderim ve mock sağlayıcı, canlı gönderim denemeleri, analitik ve AI özeti, audit/activity, metrikler, yük testleri ve kanıtlar, ADR'ler ve README |
| `fb5a56b6-…` | 2026-12-03 21:38–22:14 | Panel tasarımı: UI UX Pro Max kurulumu, tema seçimi, UX değerlendirmesi ve 14 maddenin uygulanması |
| Teslim öncesi oturum | 2026-12-04 | Teslim maddelerine göre boşluk analizi; `docker compose up` ile `.env` ve anahtar olmadan çalışma, mock Claude; giriş, kullanıcı yönetimi, geçici şifre, TOTP ve CASL ile kişi bazlı yetkiler; temiz kurulumda uçtan uca deneme; gerçek API kanıtları; `DECISIONS.md` ve bu dosya. Export'u oturum kapanınca `ai-sessions/`'a eklenir. |

Son değişikliklerin de bir kaydı olması için teslim şöyle yapılır: kodu değiştiren son oturum kapanır, hook onu export eder; yeni bir oturumda yalnızca `ai-sessions/` commit'lenir ve push edilir.
