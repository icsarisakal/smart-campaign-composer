# ADR-0004: Claude HTML yazmaz; içerik blokları marka temasına yerleştirilir

- Durum: Kabul edildi
- Tarih: 2026-12-03

## Bağlam

E-posta HTML'i e-posta istemcilerinde tutarlı görünmeli, markaya uymalı ve güvenli olmalı (script, olay öznitelikleri, form, iframe olmamalı). Dil modelinin her kampanyada HTML yazması tutarsız görünüm, uzun ve pahalı çıktı ve kaçışlanmamış içerik riski getirir.

## Karar

- Claude yapılandırılmış bloklar yazar: `subject` ≤ 78, `preheader` ≤ 110, `headline` ≤ 90, 1–5 paragraf ≤ 600, `cta {label ≤ 30, url}`. CTA adresi https ve marka sitesinin alan adında olmalıdır.
- Bloklar Go `html/template` ile Marka Teması'na yerleştirilir; içerik her zaman kaçışlanır. Düz metin sürümü ayrıca üretilir.
- Tema sohbetle (`theme@v1`) ya da elle düzenlenir; her değişiklik `theme_revisions`'a yeni sürüm olarak yazılır. Doğrulama hem sohbette hem elle aynıdır: şablon render edilmeli, gerekli yer tutucular görünmeli, script/`on*`/`javascript:`/form/iframe/meta refresh ve CSS'te `@import`/`expression` yasak.
- `{{ad}}` tek kişiselleştirme yer tutucusudur; gönderimde doldurulur (HTML'de kaçışlanarak). Abonelikten çıkma linki gönderimde alıcıya özel, imzalı bir linkle değiştirilir.

## Değerlendirilen seçenekler

- **Claude'un tam HTML yazması:** her kampanyada farklı görünüm, sanitize etme yükü, daha çok token.
- **MJML gibi bir şablon dili:** ek araç ve derleme adımı; `html/template` yeterli.

## Sonuçlar

- Onaylanan e-postanın HTML'i `campaign_contents.body_html`'de saklanır; tema sonradan değişse de gönderilen e-posta onaylananla aynıdır.
- SMS'te ret metni marka ayarlarından eklenir; Claude yazmaz. Boyut en kötü duruma göre (segmentteki en uzun ad, GSM-7 dışı harf) hesaplanır.
