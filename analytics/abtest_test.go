package analytics

import (
	"math"
	"testing"
	"time"

	"app/models"
)

func TestCompareNamesAWinnerOnlyForASignificantDifference(t *testing.T) {
	// 10% against 5% of 1,000: z ≈ 4.2.
	c := Compare(100, 1000, 50, 1000, true)
	if !c.Significant || c.Winner == nil || *c.Winner != models.VariantA || c.PValue > 0.001 {
		t.Errorf("comparison = %+v, want A to win clearly", c)
	}

	// 6% against 5% of 1,000: z ≈ 0.98, p ≈ 0.33.
	c = Compare(60, 1000, 50, 1000, true)
	if c.Significant || c.Winner != nil || math.Abs(c.PValue-0.33) > 0.01 {
		t.Errorf("comparison = %+v, want no winner at p ≈ 0.33", c)
	}
}

func TestCompareNeedsEnoughDeliveriesForAWinner(t *testing.T) {
	c := Compare(30, 60, 5, 60, false)

	if !c.Significant || c.Winner != nil {
		t.Errorf("comparison = %+v, want significant but no winner on small samples", c)
	}
}

func TestCompareWithoutDataIsInconclusive(t *testing.T) {
	c := Compare(0, 0, 0, 10, true)

	if c.PValue != 1 || c.Significant || c.Winner != nil {
		t.Errorf("comparison = %+v", c)
	}
}

func TestBucketForKeepsTheTimelineShort(t *testing.T) {
	for span, want := range map[time.Duration]time.Duration{
		30 * time.Minute:    time.Minute,
		3 * time.Hour:       5 * time.Minute,
		48 * time.Hour:      time.Hour,
		10 * 24 * time.Hour: 6 * time.Hour,
	} {
		if got := BucketFor(span); got != want {
			t.Errorf("BucketFor(%s) = %s, want %s", span, got, want)
		}
	}
}
