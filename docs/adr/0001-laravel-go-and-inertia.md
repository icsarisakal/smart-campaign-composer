# ADR-0001: Backend için Laravel Go (beta), arayüz için Inertia + React

- Durum: Kabul edildi
- Tarih: 2026-12-03

## Bağlam

Sistem bir web arayüzü, bir kuyruk, zamanlanmış işler, günlerce bekleyebilen bir kampanya akışı, toplu gönderim ve gözlemlenebilirlik istiyor. Tek kişilik bir case çalışması olduğu için bu parçaların ayrı ayrı kurulup birbirine bağlanması zaman alır; Go'nun eşzamanlılığı ise toplu gönderim için iyi bir uyum.

## Karar

- Backend Laravel Go (beta). Sürüm `go.mod`'da sabit; yalnızca kullanıcı onayıyla yükseltilir.
- Kuyruk `database` sürücüsü (Redis yok), kampanya akışı Laravel Go Workflows, oturumlar ve cache PostgreSQL'de.
- Arayüz Inertia + React + TypeScript + Tailwind; ayrı bir SPA ve API katmanı yok.
- Framework'ün karşılamadığı yerler kendi paketimizde native Go ile yazılır, framework fork'lanmaz: SMS/e-posta sağlayıcıları (`delivery`), Prometheus metrikleri (`metrics`), Claude istemcisi (`llm`).

## Değerlendirilen seçenekler

- **Laravel (PHP) + Horizon:** olgun ama toplu gönderimde süreç başına bellek ve eşzamanlılık daha pahalı; workflow için ayrı bir araç gerekirdi.
- **Saf Go (chi/echo + river/asynq + Temporal):** esnek ama kuyruk, workflow, oturum, doğrulama ve Inertia'yı ayrı ayrı bağlamak gerekirdi.
- **Laravel Go:** hepsi tek framework'te; bedeli beta olması ve eğitim verisinde olmaması.

## Sonuçlar

- API tahmin edilmez; her iş kurulu sürümün dokümanına bakılarak yazılır (`.agents/skills/writing-laravel-go-apps`).
- Beta olduğu için bazı kenar durumlar uygulamada çözüldü: enum kolonu view'a bağlıyken `Change()` kullanılamaz (ham SQL ile check constraint), testlerde paralel workflow adımları aynı transaction'ı paylaşır (`db.Concurrent`), Vite geliştirme sunucusu yeni sayfa klasörünü bind mount üzerinden görmeyebilir.
- Tek bir imaj `app`, `worker` ve `scheduler` olarak üç kez çalışır.
