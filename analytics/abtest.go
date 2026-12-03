package analytics

import (
	"math"

	"app/models"
)

const (
	// significance is the p-value below which a difference counts.
	significance = 0.05
	// minDelivered is the fewest delivered messages a variant needs before a test
	// names a winner; below it a few clicks decide too much.
	minDelivered = 100
)

// ABTest compares the e-mail variants on clicks and conversions.
type ABTest struct {
	DeliveredA int64      `json:"delivered_a"`
	DeliveredB int64      `json:"delivered_b"`
	Click      Comparison `json:"click"`
	Conversion Comparison `json:"conversion"`
	// Enough reports whether both variants reached minDelivered.
	Enough bool `json:"enough"`
}

// Comparison is a two-proportion z-test of one rate between the variants. Winner
// is set only when the difference is significant and both samples are large enough.
type Comparison struct {
	A           float64         `json:"a"`
	B           float64         `json:"b"`
	PValue      float64         `json:"p_value"`
	Significant bool            `json:"significant"`
	Winner      *models.Variant `json:"winner"`
}

func compareVariants(funnels []Funnel) *ABTest {
	var a, b *Funnel
	for i := range funnels {
		if funnels[i].Channel != models.Email {
			continue
		}
		switch funnels[i].Variant {
		case models.VariantA:
			a = &funnels[i]
		case models.VariantB:
			b = &funnels[i]
		}
	}
	if a == nil || b == nil {
		return nil
	}

	enough := a.Delivered >= minDelivered && b.Delivered >= minDelivered

	return &ABTest{
		DeliveredA: a.Delivered,
		DeliveredB: b.Delivered,
		Click:      Compare(a.Clicked, a.Delivered, b.Clicked, b.Delivered, enough),
		Conversion: Compare(a.Converted, a.Delivered, b.Converted, b.Delivered, enough),
		Enough:     enough,
	}
}

// Compare tests whether xa of na and xb of nb differ. enough lets it name a winner.
func Compare(xa, na, xb, nb int64, enough bool) Comparison {
	c := Comparison{A: share(xa, na), B: share(xb, nb), PValue: 1}
	if na == 0 || nb == 0 {
		return c
	}

	pooled := float64(xa+xb) / float64(na+nb)
	se := math.Sqrt(pooled * (1 - pooled) * (1/float64(na) + 1/float64(nb)))
	if se == 0 {
		return c
	}
	z := (c.A - c.B) / se
	c.PValue = math.Erfc(math.Abs(z) / math.Sqrt2)
	c.Significant = c.PValue < significance

	if c.Significant && enough {
		winner := models.VariantA
		if c.B > c.A {
			winner = models.VariantB
		}
		c.Winner = &winner
	}

	return c
}
