# ADR-0007: Gönderim: kanal başına chunk'lar, ortak hız sınırı, mesaj başına satır kilidi ve idempotency

- Durum: Kabul edildi
- Tarih: 2026-12-04

## Bağlam

Bir kampanya on binlerce mesaj gönderir. Sağlayıcıların hız sınırı vardır (SMS 50/sn, e-posta 100/sn), birden çok worker aynı anda çalışır, işler yeniden denenebilir ya da yarıda kesilebilir. Aynı mesaj iki kez gönderilmemeli, izni geri çekilen ya da kara listeye alınan müşteriye gönderim anında da mesaj gitmemeli, iptal gönderimi durdurmalı.

## Karar

- **Yazma:** Gönderim başlarken mesajlar kanal başına tek bir `INSERT … SELECT` ile yazılır; `idempotency_key` = `campaign:customer:channel:variant` ve `ON CONFLICT DO NOTHING`.
- **Parçalama:** Her chunk tek bir kanalın en çok 1.000 mesajını alır ve kanalların chunk'ları batch'te sırayla dizilir (SMS, e-posta, SMS, …). Batch `AllowFailures` ile gönderilir; `Finally` callback'i workflow'u uyandırır.
- **Gönderim anı kontrolü:** Chunk önce tek bir UPDATE ile gönderilemeyecekleri `skipped` yapar (iptal, izin geri çekildi, kara liste, frekans sınırı).
- **Hız sınırı:** Bütün worker'lar için ortak `rate.Attempt` (anahtar `provider:<kanal>`, cache'te). 0,5 saniyeden kısa beklemeler job içinde beklenir; daha uzunu job'u kuyruğa geri bırakır.
- **Mesaj başına kilit:** Her mesaj kendi transaction'ında `FOR UPDATE SKIP LOCKED` ile kilitlenir; `queued` değilse atlanır. Yeniden çalışan chunk kaldığı yerden devam eder, iki worker aynı mesajı göndermez; sağlayıcı da aynı idempotency key'i ikinci kez göndermez.
- **Hatalar:** Kalıcı ret yalnızca o mesajı `failed` yapar. Geçici hatada mesaj `queued` kalır ve chunk devam eder; chunk sonunda job hata döner ve tekrar deneme yalnızca kalanları gönderir. Art arda 5 geçici hata chunk'ı durdurur (sağlayıcı çökmüş sayılır).

## Değerlendirilen seçenekler

- **Mesaj başına bir job:** kuyruk tablosuna on binlerce satır, batch takibi pahalı.
- **Ardışık ID aralıklarıyla chunk:** mesajlar kanal kanal yazıldığı için ilk chunk'ların hepsi SMS oluyordu; worker'lar SMS sınırını paylaşırken e-posta sınırı boş kaldı.
- **Geçici hatada chunk'ı durdurmak:** %0,2'lik hata oranında 1.000'lik her chunk bir iki kez takılıp 5 dakikaya varan beklemelere girdi.

## Sonuçlar

Yük testi (20 bin müşteri, SMS + e-posta, `QUEUE_CONCURRENCY=4`, mock sağlayıcı ve olaylarıyla):

| | Ardışık chunk'lar | Kanal başına, sırayla |
|---|---|---|
| Mesaj | 24.820 | 24.071 |
| Batch süresi | 6 dk 5 sn | 4 dk 25 sn |
| SMS hızı | 44/sn | 48,6/sn (sınır 50) |
| E-posta hızı | 95/sn (SMS bittikten sonra) | 55/sn (baştan, SMS ile birlikte) |

- Mesajların yazılması yarım saniye sürdü (24 bin satır).
- Bir chunk tek goroutine'de mesaj başına birkaç veritabanı gidiş-dönüşü yapar (hız sınırı, kilit, güncelleme, olay job'u); yaklaşık 25–30 mesaj/sn işler. Dört worker goroutine'iyle iki SMS ve iki e-posta chunk'ı aynı anda çalıştığından e-posta 100/sn sınırına ulaşamadı. Toplam hız `QUEUE_CONCURRENCY` ile ölçeklenir; iki kanalı sınırında çalıştırmak için 6–8 önerilir.
- Ölçek büyürse sıradaki adımlar: hız sınırından toplu yer almak, mesaj güncellemelerini toplu yazmak, cache'i Redis'e taşımak.
