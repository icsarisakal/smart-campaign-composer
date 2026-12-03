# Tasarım Sistemi: Smart Campaign Composer ("Composer Light")

> **Okuma sırası:** Bir sayfa üzerinde çalışırken önce `design-system/smart-campaign-composer/pages/<sayfa>.md` var mı bak.
> Varsa o dosyadaki kurallar bu dosyayı **ezer**; yoksa yalnızca bu dosya geçerlidir.

---

**Ürün:** Pazarlamacının doğal dille yazdığı kampanya isteğini Claude ile plan, segment ve içeriğe çeviren, insan onayına sunan, gönderen ve raporlayan iç panel.
**Kullanıcı:** Masaüstünde çalışan pazarlama ekibi. Ekranlar okunur, karşılaştırılır, onaylanır; nadiren hızlı veri girişi yapılır.
**Kaynak:** UI UX Pro Max (`.claude/skills/ui-ux-pro-max`) çıktısı üzerinden seçildi, 2026-12-04.
**Ayarlar:** Çeşitlilik 3/10 (sade) · Hareket 2/10 (çok hafif) · Yoğunluk 7/10 (panel)

### Skill önerisinden sapmalar ve nedenleri

| Skill önerisi | Seçim | Neden |
|---|---|---|
| Koyu glassmorphism, "Real-Time / Operations Landing" deseni | Açık, sade "Data-Dense Dashboard" | Öneri bir landing page desenine dayanıyordu. Panel uzun metin okuma ve onay üzerine kurulu; açık zemin bunun için daha okunaklı. |
| Ürün eşleşmesi "Marketing Agency" (pembe, brutalism) | Kurumsal indigo | Ajans vitrini değil, iç araç. Dikkat dağıtmayan, durum renklerini öne çıkaran bir palet gerekiyor. |
| Fira Code + Fira Sans | Instrument Sans (mevcut), sayılar `tabular-nums` | Yazı tipi zaten yüklü ve Türkçe karakterleri iyi taşıyor. Ek font isteği yok. Monospace yalnızca JSON/ID için sistem fontu. |
| GSAP scroll reveal | Hareket yok, yalnızca 150–200 ms durum geçişleri | Panelde kaydırma animasyonu bilgi taşımıyor; `prefers-reduced-motion` her yerde geçerli. |

---

## Renkler

Bileşenler ham Tailwind renkleri (`stone-*`, `emerald-*`…) kullanmaz; yalnızca aşağıdaki anlamsal token'ları kullanır. Token'lar `resources/css/app.css` içindeki `@theme` bloğundadır ve `bg-primary`, `text-ink-muted`, `border-line` gibi sınıflar üretir.

| Rol | Token | Hex | Kullanım | Kontrast |
|---|---|---|---|---|
| Zemin | `canvas` | `#F8FAFC` | Sayfa arka planı | |
| Yüzey | `surface` | `#FFFFFF` | Kartlar, kenar çubuğu, tablolar | |
| Sakin yüzey | `subtle` | `#F1F5F9` | Kart içi kutular, kod blokları, hover | |
| Çizgi | `line` | `#E2E8F0` | Kenarlıklar, ayraçlar | |
| Güçlü çizgi | `line-strong` | `#CBD5E1` | Form alanı kenarlığı | |
| Metin | `ink` | `#0F172A` | Ana metin | 17.9:1 |
| İkincil metin | `ink-muted` | `#475569` | Açıklama, tablo başlığı | 7.6:1 |
| Soluk metin | `ink-subtle` | `#64748B` | Zaman damgası, yardımcı not | 4.8:1 (beyaz), 4.6:1 (zemin) |
| Ana renk | `primary` | `#4F46E5` | Birincil düğme, aktif menü, odak halkası | beyaz metin 6.3:1 |
| Ana renk hover | `primary-hover` | `#4338CA` | | 7.9:1 |
| Ana renk zemin | `primary-soft` / `primary-ink` | `#EEF2FF` / `#4338CA` | Aktif menü öğesi, seçili kart | 7.1:1 |
| Claude | `ai` / `ai-soft` / `ai-ink` | `#7C3AED` / `#F5F3FF` / `#5B21B6` | Claude'un yazdığı, sorduğu, özetlediği her şey | 8.2:1 |
| Başarı | `success` / `success-soft` / `success-ink` | `#047857` / `#ECFDF5` / `#065F46` | Onaylandı, gönderildi, "Onayla" düğmesi | beyaz 5.5:1, 7.3:1 |
| Uyarı | `warning` / `warning-soft` / `warning-ink` | `#B45309` / `#FFFBEB` / `#92400E` | Bekliyor, eski plana göre, segment uyarısı | 6.8:1 |
| Tehlike | `danger` / `danger-hover` / `danger-soft` / `danger-ink` | `#DC2626` / `#B91C1C` / `#FEF2F2` / `#991B1B` | Hata, reddedildi, iptal | beyaz 4.8:1, 7.6:1 |
| Bilgi | `info` / `info-soft` / `info-ink` | `#0369A1` / `#F0F9FF` / `#075985` | Planlandı, gönderiliyor | 7.1:1 |

**Kurallar**
- Renk tek başına anlam taşımaz: her durum rozeti ikon **ve** metin içerir.
- Grafik serileri `components/charts/format.ts` içindeki doğrulanmış kategorik paletten gelir; eksen ve ızgara `ink-subtle` ve `line`'dır.
- Sayfa geçiş çubuğu `primary` rengindedir.

## Kampanya aşamaları

| Aşama | Etiket | Ton | İkon (lucide) |
|---|---|---|---|
| generating | Claude yazıyor | ai | `Sparkles` (nabız) |
| clarifying | Cevap bekliyor | ai | `MessageCircleQuestion` |
| review | Onay bekliyor | warning | `ClipboardCheck` |
| scheduled | Planlandı | info | `CalendarClock` |
| ready_to_send | Gönderime hazır | info | `Send` |
| sending | Gönderiliyor | info | `LoaderCircle` (nabız) |
| sent | Gönderildi | success | `CircleCheck` |
| summarizing | Özetleniyor | ai | `Sparkles` (nabız) |
| failed | Hata | danger | `CircleAlert` |
| cancelled | İptal | neutral | `Ban` |

Parça onayları: bekliyor `warning` + `Clock`, onaylandı `success` + `CircleCheck`, reddedildi `danger` + `CircleX`, eski plana göre `warning` + `TriangleAlert`.

## Tipografi

- **Font:** Instrument Sans 400/500/600 (bunny.net). Monospace: `ui-monospace` sistem yığını.
- **Ölçek:** 12 (etiket, zaman) · 14 (gövde, tablo) · 16 (form alanı, kart başlığı) · 20 (bölüm) · 24 (sayfa başlığı) · 30 (KPI değeri).
- **Ağırlık:** başlık 600, etiket 500, gövde 400.
- **Sayılar:** tablo, KPI ve süre gösteren her yerde `tabular-nums`.
- **Satır uzunluğu:** uzun metin (brief, Claude özeti) `max-w-prose`.
- **Dil:** `<html lang="tr">`. Büyük harf dönüşümü Türkçe kurala göre yapılır (i → İ).

## Boşluk, yüzey, gölge

| Token | Değer | Kullanım |
|---|---|---|
| Boşluk | 4 px ızgarası; kart içi 20–24 px, kartlar arası 24 px, tablo satırı 40 px | |
| Köşe | `rounded-lg` (8 px) kart, `rounded-md` (6 px) düğme/alan, `rounded-full` rozet | |
| Gölge | `shadow-xs` kart; `shadow-lg` yalnızca açılır pencere, sabit eylem çubuğu ve bildirim | |
| Katman | içerik 0 · sabit eylem çubuğu 20 · mobil menü 40 · bildirim 50 · diyalog (native top layer) | |

## Düzen

- **Kenar çubuğu (lg ve üstü):** sol tarafta sabit, 240 px, beyaz yüzey, sağda `line` kenarlığı. Üstte ürün adı ve "Yeni kampanya" birincil düğmesi; altında iki grup:
  - **Çalışma:** Dashboard (`LayoutDashboard`), Kampanyalar (`Megaphone`), Segment Lab (`FlaskConical`)
  - **Yapılandırma:** Temalar (`Palette`), Marka (`Store`), AI ayarları (`Bot`), Denetim (`ScrollText`)
- **Aktif öğe:** `primary-soft` zemin, `primary-ink` metin, `aria-current="page"`.
- **Mobil (< lg):** üst çubukta menü düğmesi (`aria-expanded`), menü soldan açılan çekmece; Esc, arka plana tıklama ve sayfa değişimi kapatır.
- **İçerik:** `max-w-7xl`, yatay 24–32 px. Sayfa başlığı, isteğe bağlı açıklama ve sağda sayfa eylemleri.
- **Atlama bağlantısı:** "İçeriğe geç", ilk odaklanan öğe.
- **Tablolar:** her tablo `overflow-x-auto` sarmalayıcı içinde; yatay sayfa kaydırması olmaz.

## Bileşenler (`resources/js/components/ui/`)

| Bileşen | Sözleşme |
|---|---|
| `Button` | Türler `primary`, `secondary`, `ghost`, `success`, `danger`; boyutlar `sm`, `md`. `loading` verilince devre dışı kalır, `aria-busy` alır, ikonun yerinde dönen gösterge çıkar. `buttonClass()` aynı görünümü `Link`'e verir. |
| `Card` | Başlık, isteğe bağlı açıklama, sağda eylemler; beyaz yüzey, `line` kenarlık, `shadow-xs`. `id` verilirse bağlantı hedefidir (`scroll-mt`). |
| `Badge` | Ton (`neutral`, `primary`, `ai`, `success`, `warning`, `danger`, `info`) + ikon + metin. |
| `StageBadge`, `ApprovalBadge` | Yukarıdaki tablolardan türetilir; başka yerde aşama rengi yazılmaz. |
| `Field` | Görünür etiket, isteğe bağlı yardım metni, alanın hemen altında hata; hata `aria-describedby` ile alana bağlıdır, alan `aria-invalid` alır. |
| `ConfirmDialog` | Native `<dialog>`; başlık, açıklama, vazgeç + onay düğmesi. Geri alınamaz işlemde onay düğmesi `danger`. Odak açılınca vazgeç düğmesinde. |
| `EmptyState` | İkon, başlık, kısa açıklama ve varsa tek eylem. |
| `Skeleton` | Claude içerik üretirken kartın yerini tutar; `motion-safe:animate-pulse`. |
| `FlashToast` | Sağ üstte. Başarı mesajı 5 sn sonra kaybolur, hata kalır. İkisi de kapatılabilir. `role="status"` / `role="alert"`, odak çalmaz. |

## Kampanya sayfası (onay ekranı)

1. **Başlık satırı:** kampanya adı, `StageBadge`, Claude çalışırken canlı durum metni (`aria-live="polite"`), brief katlanabilir kartta.
2. **Onay adımları:** Plan · Segment · SMS · E-posta A/B. Her adım ikon ve durum metniyle, ilgili karta bağlantıdır. Gönderimden sonra gizlenir.
3. **Parça kartları:** sağ üstte Düzenle · Yeniden üret · Reddet · Onayla. İstek sürerken kartın bütün düğmeleri kapalıdır. Reddetmek onay ister.
4. **Claude üretirken:** henüz gelmeyen parçalar için iskelet kart.
5. **Onay ve planlama çubuğu:** lg ve üstünde ekranın altına yapışık (`sticky bottom`). Solda eksikler özeti, sağda "Hemen / Şu zamanda" ve "Onayla ve planla". Mobilde normal akışta kalır, odaklanan öğeyi örtmez.
6. **İptal:** `ConfirmDialog` ile, `danger` tonunda.

## Hareket

- Yalnızca renk, opaklık ve gölge geçişleri: 150 ms (hover), 200 ms (açılır öğe). Boyut veya konum animasyonu yok.
- `prefers-reduced-motion: reduce` altında bütün animasyon ve geçişler kapanır; nabız göstergeleri durağan görünür.

## Erişilebilirlik

- Her etkileşimli öğede görünür odak: `:focus-visible` için 2 px `primary` çerçeve, 2 px boşluk.
- Tıklanabilir öğelerde `cursor: pointer`; devre dışı öğelerde `cursor: not-allowed` ve %50 opaklık.
- İkon tek başına düğmeyse `aria-label`; metinle birlikteyse ikon `aria-hidden`.
- Başlık sırası atlanmaz: sayfada tek `h1`, kartlarda `h2`.
- Hedef boyutu en az 32 px (masaüstü panel); mobil menü ve birincil düğmeler 40 px.

## Yasaklar

- ❌ Emoji ya da metin karakteri ikon olarak (`✓`, `…`, `←`, `→`): `lucide-react` kullan.
- ❌ Bileşen içinde ham hex veya ham Tailwind renk paleti (`stone-*`, `emerald-*`).
- ❌ `window.confirm` / `window.alert`.
- ❌ Hataları formun altında toplu listelemek; alanın hatası alanın altında. Alana bağlanamayan genel hata formun üstünde, `role="alert"`.
- ❌ Saat dilimi verilmemiş tarih: bütün tarihler `formatDateTime` ile İstanbul saatinde.
- ❌ Dar ekranda yatay sayfa kaydırması.

## Teslim öncesi kontrol

- [ ] `npm run types:check` ve `npm run check` temiz
- [ ] Klavyeyle bütün sayfa gezilebiliyor, odak her yerde görünür
- [ ] 375, 768, 1024, 1440 px genişlikte yatay sayfa kaydırması yok
- [ ] Durumlar ikon + metinle okunuyor
- [ ] Hareket azaltma açıkken nabız ve geçişler duruyor
