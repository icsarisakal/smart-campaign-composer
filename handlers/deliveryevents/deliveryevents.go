// Package deliveryevents takes the SMS and e-mail providers' event webhooks.
package deliveryevents

import (
	"encoding/json"
	"io"
	"net/http"

	"go.laravel.com/web"

	"app/delivery"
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
		return web.Abort(http.StatusUnauthorized)
	}

	var e delivery.Event
	if err := json.Unmarshal(body, &e); err != nil {
		return web.Abort(http.StatusBadRequest)
	}
	if e.ProviderEventID == "" || e.ProviderMessageID == "" || !sending.Known(e.Event) {
		return web.Abort(http.StatusUnprocessableEntity)
	}

	recorded, err := sending.Record(r, ch, e)
	switch {
	case err != nil:
		return web.Fail(err)
	case recorded == sending.EventUnknownMessage:
		return web.Abort(http.StatusNotFound)
	case recorded == sending.EventDuplicate:
		return web.JSON(map[string]string{"status": "duplicate"})
	}

	return web.JSON(map[string]string{"status": "recorded"})
}
