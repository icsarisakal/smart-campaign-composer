# ADR-0002: Claude'dan yapılandırılmış çıktı, iş kuralı doğrulaması ve istemci taraflı yedek model

- Durum: Kabul edildi
- Tarih: 2026-12-03

## Bağlam

Plan, segment, içerik, tema ve özet Claude'dan gelir ve hepsi makine tarafından işlenir. Çıktının şekli her zaman doğru olmalı; içerik ise şemanın ifade edemediği kurallara uymalı (SMS en çok 2 parça, CTA marka alan adında, B varyantının konusu A'dan farklı…). Claude'a erişim kesintiye uğrayabilir, bazı istekler reddedilebilir.

## Karar

- Her adım versiyonlu bir prompt ve JSON Schema ile (`plan@v1`, `segment@v1`, `content.sms@v1`, `content.email@v1`, `theme@v1`, `summary@v1`) yapılandırılmış çıktı ister (`output_config.format`). Şema API tarafında garanti edilir.
- Go tarafındaki `Validate` iş kurallarını kontrol eder; ihlaller liste halinde Claude'a geri gönderilir. En fazla 2 düzeltme, toplam 3 çağrı. Sonra çıktı `InvalidOutputError` ile reddedilir.
- Ret, 429 ya da SDK'nın tekrarlarına rağmen süren kesintide istek bir kez yedek modelle denenir; üretimin kalan denemeleri de yedekle sürer. Yedek istemci tarafındadır.
- Her çağrı token, cache, maliyet ve süreyle `ai_generations`'a yazılır; aynı veriler Prometheus'a gider.
- Model panelden seçilir (Opus 5.5, Sonnet 5.5, Haiku 5.5); her üretim ayarı o an okur.

## Değerlendirilen seçenekler

- **Tool use ile zorunlu araç:** Opus 5.5 ve Sonnet 5.5 `tool_choice: any/tool`'u reddediyor; amaç zaten şemalı JSON almak.
- **Serbest metinden JSON ayıklama:** kırılgan, şema garantisi yok.
- **API'nin sunucu taraflı `fallbacks` özelliği:** izinli hedefler kısıtlı (Opus 5.5 için yalnızca `claude-opus-5` / `claude-opus-4-8`, Haiku 5.5 için hiç yok).

## Sonuçlar

- Kurala uymayan çıktı ve ret workflow'da `workflow.Fatal` olur; aynı isteği tekrarlamak aynı maliyetle aynı sonucu verir. 429/503'te `workflow.RetryAfter` kullanılır.
- Testler gerçek ağa çıkmaz: `llm.Fake` prompt adına göre senaryolu cevap verir.
- Sistem prompt'u cache'lenir; değişken içerik kullanıcı mesajındadır.
