package sending

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"html"
	"net/url"
	"strings"

	"app/brand"
	"app/delivery"
	"app/models"
	"app/sms"
)

// composer turns a campaign's approved content into one recipient's message: the
// first name filled in, the opt-out text on an SMS, and an unsubscribe link of the
// recipient's own in an e-mail.
type composer struct {
	contents map[int64]models.CampaignContent
	brand    brand.Settings
	secret   string
}

func (c *composer) content(r recipient) (models.CampaignContent, error) {
	content, ok := c.contents[r.CampaignContentID]
	if !ok || content.BodyText == nil {
		return content, fmt.Errorf("message %d has no content to send", r.ID)
	}

	return content, nil
}

func (c *composer) sms(r recipient) (string, error) {
	content, err := c.content(r)
	if err != nil {
		return "", err
	}

	return sms.Personalize(sms.Compose(*content.BodyText, c.brand.SMSOptOut), r.FirstName), nil
}

func (c *composer) email(r recipient) (delivery.Email, error) {
	content, err := c.content(r)
	if err != nil || content.BodyHTML == nil || content.Subject == nil {
		return delivery.Email{}, fmt.Errorf("message %d has no e-mail to send", r.ID)
	}

	base := c.brand.UnsubscribeURL
	link := UnsubscribeLink(base, r.ID, c.secret)
	body := *content.BodyHTML
	if base != "" {
		body = strings.ReplaceAll(body, html.EscapeString(base), html.EscapeString(link))
	}
	text := *content.BodyText
	if base != "" {
		text = strings.ReplaceAll(text, base, link)
	}

	return delivery.Email{
		Subject: sms.Personalize(*content.Subject, r.FirstName),
		HTML:    sms.Personalize(body, html.EscapeString(r.FirstName)),
		Text:    sms.Personalize(text, r.FirstName),
	}, nil
}

// UnsubscribeLink is base with the message it was sent in, signed so the link
// cannot be guessed for another recipient.
func UnsubscribeLink(base string, messageID int64, secret string) string {
	mac := hmac.New(sha256.New, []byte(secret))
	fmt.Fprintf(mac, "unsubscribe:%d", messageID)
	token := fmt.Sprintf("%d.%s", messageID, hex.EncodeToString(mac.Sum(nil))[:20])

	separator := "?"
	if strings.Contains(base, "?") {
		separator = "&"
	}

	return base + separator + "u=" + url.QueryEscape(token)
}
