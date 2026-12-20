package integrations

import (
	"bytes"
	"fmt"

	"github.com/go-pdf/fpdf"
)

type Label struct {
	Bakery, Product, Ingredients, Allergens, Registration, Disclosure string
	WeightGrams                                                       int
}

// LabelPDF keeps every required field and rejects layouts that cannot contain it.
func LabelPDF(l Label, size string) ([]byte, error) {
	if l.Bakery == "" || l.Product == "" || l.Ingredients == "" || l.Allergens == "" || l.Registration == "" || l.Disclosure == "" || l.WeightGrams < 1 {
		return nil, fmt.Errorf("missing label fields")
	}
	var w, h float64
	switch size {
	case "letter":
		w, h = 215.9, 279.4
	case "a4":
		w, h = 210, 297
	case "thermal":
		w, h = 101.6, 152.4
	default:
		return nil, fmt.Errorf("unsupported label size")
	}
	lines := []string{l.Bakery, l.Product, fmt.Sprintf("Net wt. %d g", l.WeightGrams), "Registration: " + l.Registration, "Ingredients: " + l.Ingredients, "Contains: " + l.Allergens, l.Disclosure}
	for _, s := range lines {
		for _, r := range s {
			if r < 32 || r > 126 {
				return nil, fmt.Errorf("label contains unsupported characters")
			}
		}
	}
	pdf := fpdf.NewCustom(&fpdf.InitType{UnitStr: "mm", Size: fpdf.SizeType{Wd: w, Ht: h}})
	pdf.SetAutoPageBreak(false, 0)
	pdf.AddPage()
	pdf.SetFont("Helvetica", "", 12)
	pdf.SetXY(6, 6)
	for _, s := range lines {
		wrapped := pdf.SplitLines([]byte(s), w-12)
		if pdf.GetY()+float64(len(wrapped))*6+3 > h-6 {
			return nil, fmt.Errorf("required text does not fit this label size")
		}
		pdf.MultiCell(w-12, 6, s, "", "L", false)
		pdf.Ln(3)
	}
	var b bytes.Buffer
	if e := pdf.Output(&b); e != nil {
		return nil, e
	}
	return b.Bytes(), nil
}
