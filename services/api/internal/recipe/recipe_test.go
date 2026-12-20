package recipe

import "testing"

func TestNestedAndScaling(t *testing.T) {
	items := []Component{{Name: "Starter", Amount: 200, Unit: "g", Reviewed: true, Components: []Component{{Name: "Flour", Reviewed: true, Allergens: []string{"wheat"}}}}}
	_, a, e := Analyze(items)
	if e != nil || a != "wheat" {
		t.Fatal(a, e)
	}
	batches, req, e := Scale(items, 4, 5)
	if e != nil || batches != 2 || req[0].Amount != 400 {
		t.Fatal(batches, req, e)
	}
	items[0].Components[0].Reviewed = false
	if _, _, e = Analyze(items); e == nil {
		t.Fatal("unreviewed ingredient accepted")
	}
}
