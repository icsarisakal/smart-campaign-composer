# ADR-0010: Audit log açık çağrılarla ve aynı transaction'da; activity log tamponlu

- Durum: Kabul edildi
- Tarih: 2026-12-03

## Bağlam

Kimin neyi değiştirdiği (audit) kaybolmamalı ve değişiklikle tutarlı olmalı. Kampanya zaman çizelgesi (activity) ise yoğun yazılır ve kaybı tolere edilebilir. İlk tasarım audit için model olaylarını (`ListenAtDispatch`) öngörüyordu.

## Karar

- **Audit:** `audit.Record` değişiklikle aynı transaction'da açık çağrılarla yazılır. Kayıt işlem adını, aktörü (`user`, `system`, `ai`) ve değişen alanları `{old, new}` olarak taşır. Tablo append-only; UPDATE/DELETE/TRUNCATE'i trigger reddeder. Müşteri adresi yazılmaz, ilgili mesaj ID'si yazılır.
- **Activity:** `activity.Log` satırı süreç içindeki tampona koyar; 2 saniyelik `activity.flush` tick'i tek bir INSERT ile yazar, kapanışta bir kez daha çalışır. Tablo aylık partition'lı; günlük bir job üç ay ilerisini açar.

## Değerlendirilen seçenekler

- **Model olayları (`ListenAtDispatch`):** sorgu oluşturucuyla yapılan toplu güncellemeler olay tetiklemez; olaydan aktör anlaşılmaz; işlem adları "updated" gibi genel kalır.
- **Activity'yi de senkron yazmak:** her adımda ek bir INSERT; yüksek hacimde gereksiz yük.

## Sonuçlar

- Her yeni yazma noktası audit çağrısını kendisi eklemelidir; unutulursa kayıt olmaz. Bu, kod incelemesinde ve testlerde kontrol edilir.
- Güncellemeden önce eski değer ayrı alınmalıdır: model güncellemesi aynı nesneyi yerinde değiştirir. Testler bu hatayı üç yerde yakaladı.
- Süreç ölürse son 2 saniyenin activity satırları kaybolabilir.
