// Package deliveryevents takes the SMS and e-mail providers' event webhooks.
package deliveryevents

import (
	"encoding/json"
	"io"
	"net/http"

	"go.laravel.com/web"

	"app/delivery"
	"app/metrics"
	"app/models"
	"app/sending"
)

// Store records one provider event. The body must carry the provider's HMAC
// signature. A message the application does not know yet answers 404, so the
// provider sends the event again later.
func Store(r *web.Request) *web.Response {
	ch := models.Channel(r.PathValue("channel"))
	if ch != models.SMS && ch != models.Email {
		return web.Abort(http.StatusNotFound)
	}

	body, err := io.ReadAll(r.Body)
	if err != nil {
		return web.Fail(err)
	}
	if !delivery.Verify(delivery.From(r).WebhookSecret, body, r.Header.Get(delivery.SignatureHeader)) {
		count(ch, "", "unauthorized")
		return web.Abort(http.StatusUnauthorized)
	}

	var e delivery.Event
	if err := json.Unmarshal(body, &e); err != nil {
		count(ch, "", "invalid")
		return web.Abort(http.StatusBadRequest)
	}
	if e.ProviderEventID == "" || e.ProviderMessageID == "" || !sending.Known(e.Event) {
		count(ch, "", "invalid")
		return web.Abort(http.StatusUnprocessableEntity)
	}

	recorded, err := sending.Record(r, ch, e)
	switch {
	case err != nil:
		return web.Fail(err)
	case recorded == sending.EventUnknownMessage:
		count(ch, e.Event, "unknown")
		return web.Abort(http.StatusNotFound)
	case recorded == sending.EventDuplicate:
		count(ch, e.Event, "duplicate")
		return web.JSON(map[string]string{"status": "duplicate"})
	}

	count(ch, e.Event, "recorded")

	return web.JSON(map[string]string{"status": "recorded"})
}

// count keeps the event type a label only when it is one the application knows.
func count(ch models.Channel, event models.MessageEventType, outcome string) {
	metrics.WebhookEvents.WithLabelValues(string(ch), string(event), outcome).Inc()
}
