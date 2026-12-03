# ADR-0003: Claude SQL yazmaz; izinli alan kataloğuna bağlı bir JSON DSL yazar

- Durum: Kabul edildi
- Tarih: 2026-12-03

## Bağlam

Pazarlamacı kitleyi doğal dille tarif eder ("son 14 günde sepete ekleyip almamış Ankaralılar"). Bunun SQL'e çevrilmesi gerekir; ama dil modelinin yazdığı SQL'i doğrudan çalıştırmak hem güvenlik (enjeksiyon, yetkisiz tablo) hem maliyet (ağır sorgu) hem de doğruluk (yanlış kolon, izin kuralının unutulması) riski taşır.

## Karar

- Claude `SegmentDefinitionDTO` biçiminde bir JSON yazar: kanallar, `match` (all/any), koşullar (alan, operatör, değer), olay koşulları (tür, yaptı/yapmadı, gün penceresi, en az sayı, olay özelliği filtreleri) ve dışlamalar (`no_consent` her zaman true, `freq_cap_days` 0–90).
- Tanım izinli alan kataloğuna göre doğrulanır. Her alanın SQL ifadesi katalogdadır; tanımdan hiçbir zaman sütun adı alınmaz, her değer parametre olarak bağlanır.
- Derleyici `v_customer_segment` view'ı üzerinde parametreli SQL üretir; önizleme 5 saniyelik `statement_timeout` ile çalışır.
- Önizleme ve gönderim aynı ulaşılabilirlik kuralını kullanır: izin + adres + kara listede değil + frekans sınırının dışında.

## Değerlendirilen seçenekler

- **Claude'un SQL yazması ve salt okunur rolle çalıştırılması:** yetkiyi sınırlar ama yanlış ya da pahalı sorguyu ve unutulan izin kuralını engellemez.
- **Görsel segment builder:** kapsam dışı; JSON düzenleme yeterli.

## Sonuçlar

- Claude'un hatası doğrulayıcıda yakalanır ve düzeltme döngüsüne girer; kötü niyetli ya da hatalı tanım SQL'e ulaşamaz.
- Yeni bir alan katalogda tanımlanmadan kullanılamaz.
- Gönderim, segment SQL'ini `INSERT … SELECT` içinde yeniden kullanır; 24.820 mesaj yarım saniyede yazıldı (bkz. README, yük testi).
