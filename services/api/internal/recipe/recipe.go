package recipe

import (
	"fmt"
	"math"
	"sort"
	"strings"
)

var allergens = map[string]bool{"milk": true, "eggs": true, "fish": true, "crustacean shellfish": true, "tree nuts": true, "peanuts": true, "wheat": true, "soybeans": true, "sesame": true}

type Component struct {
	Name         string      `json:"name"`
	Amount       float64     `json:"amount"`
	Unit         string      `json:"unit"`
	Allergens    []string    `json:"allergens"`
	Reviewed     bool        `json:"reviewed"`
	Components   []Component `json:"components,omitempty"`
	CrossContact string      `json:"crossContact,omitempty"`
}

func Analyze(items []Component) (string, string, error) {
	if len(items) == 0 {
		return "", "", fmt.Errorf("recipe ingredients required")
	}
	found := map[string]bool{}
	var walk func(Component, int) error
	walk = func(c Component, depth int) error {
		if depth > 8 || strings.TrimSpace(c.Name) == "" || !c.Reviewed || c.Amount < 0 || math.IsNaN(c.Amount) || math.IsInf(c.Amount, 0) {
			return fmt.Errorf("ingredient information requires review")
		}
		for _, a := range c.Allergens {
			if !allergens[strings.ToLower(a)] {
				return fmt.Errorf("unknown allergen category: %s", a)
			}
			found[strings.ToLower(a)] = true
		}
		for _, child := range c.Components {
			if e := walk(child, depth+1); e != nil {
				return e
			}
		}
		return nil
	}
	names := []string{}
	for _, c := range items {
		if c.Amount <= 0 || (c.Unit != "g" && c.Unit != "kg" && c.Unit != "ml" && c.Unit != "L" && c.Unit != "each") {
			return "", "", fmt.Errorf("invalid ingredient amount or unit")
		}
		if e := walk(c, 0); e != nil {
			return "", "", e
		}
		names = append(names, c.Name)
	}
	list := []string{}
	for a := range found {
		list = append(list, a)
	}
	sort.Strings(list)
	declaration := strings.Join(list, ", ")
	if declaration == "" {
		declaration = "No declared major allergens after ingredient review"
	}
	return strings.Join(names, ", "), declaration, nil
}

type Requirement struct {
	Name   string  `json:"name"`
	Unit   string  `json:"unit"`
	Amount float64 `json:"amount"`
}

func Scale(items []Component, yield, quantity int) (int, []Requirement, error) {
	if yield < 1 || quantity < 1 {
		return 0, nil, fmt.Errorf("positive yield and quantity required")
	}
	if _, _, e := Analyze(items); e != nil {
		return 0, nil, e
	}
	batches := (quantity + yield - 1) / yield
	out := make([]Requirement, 0, len(items))
	for _, c := range items {
		out = append(out, Requirement{c.Name, c.Unit, c.Amount * float64(batches)})
	}
	return batches, out, nil
}
