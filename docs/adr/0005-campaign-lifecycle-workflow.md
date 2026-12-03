# ADR-0005: Kampanya yaşam döngüsü tek bir kalıcı workflow; komutlar tek bir inbox'tan

- Durum: Kabul edildi
- Tarih: 2026-12-03

## Bağlam

Bir kampanya brief'ten sonuca kadar saatler ya da günler sürer: Claude üretir, pazarlamacı soru cevaplar, parçaları onaylar ya da yeniden ürettirir, planlar, gönderim zamanını bekler, gönderim biter, 48 saat sonra özet yazılır. Bu sırada süreçler yeniden başlayabilir, Claude'a erişim kesilebilir, pazarlamacı aynı anda birden çok komut gönderebilir.

## Karar

- Her kampanya bir `campaigns.lifecycle` workflow run'ıdır (`StartOnce` anahtarı `campaigns.<id>`). Fazlar: üretim, onay döngüsü, planlı bekleme, gönderim, sonuç.
- Pazarlamacının komutları (yeniden üret, onayla, yeniden planla, taslağa al) tek bir inbox'a (`campaigns.<id>.commands`) gelir ve sırayla işlenir; o fazda anlamı olmayan komut yok sayılır. İptal inbox'tan geçmez: satır kilidiyle kampanya iptal edilir ve `workflow.Cancel` çağrılır.
- Run başlarken bütün token'larını claim eder (komutlar, gönderimin uyandırması, erken özet isteği); böylece run beklemeye geçmeden gelen değerler kaybolmaz.
- İş durumu `campaigns.status`, ekrandaki aşama `campaigns.stage`'dedir. Ekran 2 saniyede bir yoklar; WebSocket yok.
- Gönderim fazı batch'in `Finally` callback'iyle uyandırılır; ayrıca 2 dakikada bir batch'e bakar.

## Değerlendirilen seçenekler

- **Durum makinesi + zamanlanmış görevler:** her bekleme ve yeniden deneme elle yazılırdı; süreç yeniden başlarken yarım kalan adımların izini sürmek zor.
- **Harici bir workflow motoru (Temporal):** güçlü ama ayrı bir servis ve SDK.

## Sonuçlar

- Workflow kodu her ilerlemede baştan oynatılır: tüm I/O step içinde, dallanma yalnızca step sonuçlarına göre, step adları benzersiz.
- Adım eklemek uçuştaki run'ları bozmaz; adım yeniden adlandırılmaz. 7. ve 8. adımdan önce biten run'lar gönderim ve özet yapmaz; onların özeti `insights.SummarizeCampaign` job'uyla yazılır.
- Kurala uymayan çıktı kalıcı hata olur; yeniden üretme hatası run'ı çökertmez, ekranda gösterilir.
