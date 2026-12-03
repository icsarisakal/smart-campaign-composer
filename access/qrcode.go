package access

import (
	"encoding/base64"

	"rsc.io/qr"
)

// QRCode renders text, such as an otpauth:// address, as a PNG data URI for an <img>.
func QRCode(text string) (string, error) {
	code, err := qr.Encode(text, qr.M)
	if err != nil {
		return "", err
	}
	code.Scale = 6

	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(code.PNG()), nil
}
