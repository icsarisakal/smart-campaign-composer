# ADR-0009: Analitik okuma anında hesaplanır; önceden toplanmış tablo yok

- Durum: Kabul edildi
- Tarih: 2026-12-03

## Bağlam

Kampanya sonuçları ve dashboard; mesaj durumlarından ve sağlayıcı olaylarından hesaplanan huniler, oranlar, gelir ve zaman serileri ister. Canlı yayın kapsam dışı; veri sayfa açılınca güncel olmalı.

## Karar

- `analytics` paketi her sayfa yüklemesinde `messages` ve `message_events`'i okur: mesaj başına olaylar lateral bir alt sorguyla `bool_or` ile tekilleştirilir, kanal ve varyanta göre gruplanır. Önceden toplanmış tablo, materialized view ya da cache yok.
- Oranlar Go'da hesaplanır: iletim gönderilenlere, diğerleri iletilenlere göre; açılma yalnızca e-postada.
- Zaman çizelgesi `date_bin` ile, aralığı 72 noktaya sığdıran kovayla sayılır. Dashboard İstanbul gününe göre gruplar.

## Değerlendirilen seçenekler

- **Olay geldikçe sayaç tablosu güncellemek:** her webhook'ta ek yazma ve kilit; tekrar olay ve geç gelen olaylarda tutarlılık zor.
- **Periyodik toplama job'u:** veriyi bayatlatır; "sayfa açılınca güncel" kuralına aykırı.

## Sonuçlar

- Doğruluk kolay: tek kaynak `messages` ve `message_events`.
- Maliyet veriyle büyür. Yük testinde (25 bin mesajlık kampanya gönderilirken 20 eşzamanlı kullanıcı) kampanya sayfası p95 ≈ 0,4 sn, dashboard p95 ≈ 0,2 sn kaldı. Veri yüz binlerce mesajı aşarsa ilk adım indeksler ve sonuç sayfası için kısa süreli cache olur.
