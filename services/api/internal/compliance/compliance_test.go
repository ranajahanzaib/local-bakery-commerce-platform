package compliance

import (
	"testing"
	"time"
)

func TestEvaluate(t *testing.T) {
	income := int64(0)
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	e := Evidence{Jurisdiction: "US-TX", Category: "bakery", TemperatureControl: "not_required", AnnualIncomeCents: &income, RegistrationID: "TX-DEMO", NetWeightGrams: 750, ExcludedFoodsAbsent: true, Training: true, Disclosures: true, AllergensReviewed: true}
	if r := Evaluate(e, now); r.Status != "requirements_met" {
		t.Fatal(r)
	}
	e.TemperatureControl = "required"
	if r := Evaluate(e, now); r.Status != "review_required" {
		t.Fatal(r)
	}
	e.Jurisdiction = "US-CA"
	if r := Evaluate(e, now); r.Status != "unsupported_jurisdiction" {
		t.Fatal(r)
	}
}
