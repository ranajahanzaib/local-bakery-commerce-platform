package integrations

import (
	"bytes"
	"testing"
)

func TestDraftLabelPDF(t *testing.T) {
	data, e := DraftLabelPDF(DraftLabel{Bakery: "Sunday Crumb", Product: "Country loaf", Ingredients: "Flour, water", Allergens: "Wheat", Disclosure: "Review required"})
	if e != nil || !bytes.HasPrefix(data, []byte("%PDF")) {
		t.Fatalf("invalid PDF: %v", e)
	}
}
func TestRejectUnsignedStripeEvent(t *testing.T) {
	if _, e := VerifyStripeEvent([]byte(`{"id":"evt_test"}`), "", "secret"); e == nil {
		t.Fatal("unsigned event accepted")
	}
}
