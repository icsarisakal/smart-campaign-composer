# ADR-0008: A/B: kararlı hash ile bölme, z-testiyle kazanan kuralı

- Durum: Kabul edildi
- Tarih: 2026-12-03

## Bağlam

E-postada A/B testi opsiyonel; kitle iki varyanta bölünür. Bölme yeniden çalışan bir adımda değişmemeli ve iki varyant yaklaşık eşit olmalı. Sonuçta küçük örneklerde ya da anlamlı olmayan farklarda "kazanan" ilan etmek pazarlamacıyı yanlış yönlendirir; Claude'un özeti de aynı hatayı yapabilir.

## Karar

- Alıcının varyantı `md5(campaign_id:customer_id)`'nin ilk baytının çift ya da tek olmasıyla belirlenir. Bölme deterministiktir; idempotency key varyantı da içerir.
- Varyantlar tık ve dönüşüm oranında (iletilenlere göre) iki oranlı z-testiyle karşılaştırılır. Kazanan yalnızca p < 0,05 ve her varyantta en az 100 iletim varsa ilan edilir; aksi halde "henüz belirsiz".
- Test sonucu (oranlar, p değeri, kazanan, yeterlilik) Claude'un özet girdisine verilir; prompt kazanan yokken varyant üstünlüğü iddia edilmemesini ister.

## Değerlendirilen seçenekler

- **Rastgele bölme:** step tekrar çalışırsa varyant değişebilir.
- **Bayesçi yaklaşım ya da sıralı test:** daha esnek ama açıklaması ve doğrulaması zor; case için z-testi yeterli ve anlaşılır.

## Sonuçlar

- Canlı denemede (3.275 iletim) A %7,1, B %5,9 tık oranı p = 0,19 ile "belirsiz" kaldı; Claude da kazanan ilan etmedi.
- Mock iki varyanta aynı oranları verdiği için gerçek bir fark ancak oranlar değiştirilerek denenebilir.
