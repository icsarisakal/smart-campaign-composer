# ADR-0006: Kendi sağlayıcı arayüzümüz, mock sağlayıcı ve HMAC imzalı webhook'lar

- Durum: Kabul edildi
- Tarih: 2026-12-03

## Bağlam

Gerçek SMS ve e-posta sağlayıcıları kapsam dışı; ama gönderim hattı gerçekçi davranmalı: sağlayıcı bazı mesajları reddeder, bazen geçici olarak cevap vermez, iletim ve etkileşim olaylarını sonradan webhook ile bildirir. Framework'ün `sms` paketi yalnızca Telnyx'i, `mail` paketi SMTP'yi desteklemiyor.

## Karar

- `delivery` paketi: `SMSSender.SendSMS` ve `EmailSender.SendEmail` sağlayıcının mesaj ID'sini ya da `PermanentError` / `TransientError` döner. Aynı idempotency key'e ilk ID dönülür, ikinci kez gönderilmez.
- Mock sağlayıcı gönderimlerin yaklaşık %1'ini kalıcı, %0,2'sini geçici hatayla reddeder. Kabul ettiği her mesajın olaylarını (iletim ya da hata, açılma, tık, dönüşüm, abonelikten çıkma) gönderim anında planlar ve gecikmeli job'larla app'e gönderir. Oranlar `.env`'den ayarlanır.
- Webhook'lar (`POST /api/webhooks/{sms,email}`) gövdenin HMAC-SHA256 imzasını doğrular; secret boşsa her istek reddedilir. Olay `provider_event_id` ile bir kez sayılır; bilinmeyen mesaj 404 döner ki sağlayıcı tekrar denesin.
- Kalıcı hata adresi kara listeye alır; abonelikten çıkma o kanaldaki izni `opt_out` yapar.
- Testlerde `delivery.Fake` kullanılır; adres başına hata senaryosu alır, ağa çıkılmaz.

## Değerlendirilen seçenekler

- **Olayları doğrudan veritabanına yazmak:** webhook yolu hiç denenmez; imza, tekrar ve bilinmeyen mesaj davranışları test edilmezdi.
- **Framework'ün sms paketi:** tek sağlayıcı, idempotency ve olay modeli yok.

## Sonuçlar

- Gerçek bir sağlayıcı eklemek arayüzü uygulamak ve webhook gövdesini eşlemekten ibaret.
- Mock olayları da gerçek HTTP ve imza yolundan geçtiği için yük testinde webhook hattı da yük alır.
