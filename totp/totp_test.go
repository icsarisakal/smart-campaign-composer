package totp

import (
	"encoding/base32"
	"strings"
	"testing"
	"time"
)

// RFC 4226 appendix D: the HOTP values of the ASCII secret "12345678901234567890".
func TestCodesMatchTheRFC4226TestVectors(t *testing.T) {
	secret := base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString([]byte("12345678901234567890"))
	want := []string{"755224", "287082", "359152", "969429", "338314", "254676", "287922", "162583", "399871", "520489"}

	for counter, code := range want {
		got, err := Code(secret, int64(counter))
		if err != nil {
			t.Fatal(err)
		}
		if got != code {
			t.Errorf("counter %d: code %s, want %s", counter, got, code)
		}
	}
}

func TestVerifyAcceptsNeighbouringStepsAndRefusesReplays(t *testing.T) {
	secret, err := NewSecret()
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 12, 4, 10, 0, 15, 0, time.UTC)
	step := Step(now)

	previous, _ := Code(secret, step-1)
	if got, ok := Verify(secret, previous, now, 0); !ok || got != step-1 {
		t.Errorf("previous step's code: step %d ok %v, want %d true", got, ok, step-1)
	}

	tooOld, _ := Code(secret, step-2)
	if _, ok := Verify(secret, tooOld, now, 0); ok {
		t.Error("a code two steps old was accepted")
	}

	current, _ := Code(secret, step)
	if _, ok := Verify(secret, current, now, step); ok {
		t.Error("a code of an already used step was accepted")
	}
	if _, ok := Verify(secret, "12345", now, 0); ok {
		t.Error("a five-digit code was accepted")
	}
}

func TestURIIsAnOtpauthAddress(t *testing.T) {
	uri := URI("Smart Campaign Composer", "ops@example.com", "JBSWY3DPEHPK3PXP")
	for _, part := range []string{"otpauth://totp/", "secret=JBSWY3DPEHPK3PXP", "issuer=Smart+Campaign+Composer", "digits=6", "period=30"} {
		if !strings.Contains(uri, part) {
			t.Errorf("uri %q has no %q", uri, part)
		}
	}
}
