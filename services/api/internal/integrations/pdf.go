package integrations

import (
	"bytes"

	"github.com/go-pdf/fpdf"
)

type DraftLabel struct{ Bakery, Product, Ingredients, Allergens, Disclosure string }

// DraftLabelPDF produces a clearly marked review copy until label validation is implemented.
func DraftLabelPDF(label DraftLabel) ([]byte, error) {
	pdf := fpdf.New("P", "mm", "Letter", "")
	pdf.AddPage()
	pdf.SetFont("Helvetica", "B", 16)
	pdf.MultiCell(0, 8, "DRAFT - NOT A VALIDATED REGULATORY LABEL", "", "L", false)
	pdf.SetFont("Helvetica", "", 12)
	for _, s := range []string{label.Bakery, label.Product, "Ingredients: " + label.Ingredients, "Contains: " + label.Allergens, label.Disclosure} {
		pdf.MultiCell(0, 7, s, "", "L", false)
	}
	var out bytes.Buffer
	if e := pdf.Output(&out); e != nil {
		return nil, e
	}
	return out.Bytes(), nil
}
