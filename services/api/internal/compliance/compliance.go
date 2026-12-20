package compliance

import (
	_ "embed"
	"encoding/json"
	"time"
)

//go:embed packs/texas-2025.json
var packJSON []byte

type Rule struct {
	ID        string `json:"id"`
	Citation  string `json:"citation"`
	Source    string `json:"source"`
	Condition string `json:"condition"`
	Severity  string `json:"severity"`
}
type Pack struct {
	Version       string `json:"version"`
	Jurisdiction  string `json:"jurisdiction"`
	EffectiveFrom string `json:"effectiveFrom"`
	LastVerified  string `json:"lastVerified"`
	Rules         []Rule `json:"rules"`
}
type Evidence struct {
	Jurisdiction        string `json:"jurisdiction"`
	Category            string `json:"category"`
	TemperatureControl  string `json:"temperatureControl"`
	Training            bool   `json:"training"`
	Disclosures         bool   `json:"disclosures"`
	AllergensReviewed   bool   `json:"allergensReviewed"`
	AnnualIncomeCents   *int64 `json:"annualIncomeCents"`
	RegistrationID      string `json:"registrationId"`
	NetWeightGrams      int    `json:"netWeightGrams"`
	ExcludedFoodsAbsent bool   `json:"excludedFoodsAbsent"`
}
type Finding struct {
	Rule    Rule   `json:"rule"`
	Message string `json:"message"`
}
type Result struct {
	Version  string    `json:"version"`
	Status   string    `json:"status"`
	Findings []Finding `json:"findings"`
}

func DefaultPack() Pack {
	var p Pack
	if json.Unmarshal(packJSON, &p) != nil {
		panic("invalid embedded rule pack")
	}
	return p
}
func Evaluate(e Evidence, at time.Time) Result { return EvaluatePack(DefaultPack(), e, at) }
func EvaluatePack(p Pack, e Evidence, at time.Time) Result {
	result := Result{Version: p.Version, Status: "requirements_met", Findings: []Finding{}}
	start, _ := time.Parse("2006-01-02", p.EffectiveFrom)
	if e.Jurisdiction != p.Jurisdiction || at.Before(start) {
		result.Status = "unsupported_jurisdiction"
		return result
	}
	for _, r := range p.Rules {
		passed := false
		message := ""
		switch r.Condition {
		case "excluded_foods_absent":
			passed = e.ExcludedFoodsAbsent
			message = "Review ingredients for excluded food categories."
		case "training":
			passed = e.Training
			message = "Confirm accredited food-handler training."
		case "non_tcs_bakery":
			passed = e.Category == "bakery" && e.TemperatureControl == "not_required"
			message = "Only reviewed non-TCS bakery products are supported."
		case "disclosures":
			passed = e.Disclosures && e.RegistrationID != "" && e.NetWeightGrams > 0
			message = "Confirm required labeling and pre-payment disclosures."
		case "allergens_reviewed":
			passed = e.AllergensReviewed
			message = "Review all ingredients and allergen information."
		}
		if !passed {
			result.Findings = append(result.Findings, Finding{r, message})
			if r.Severity == "review_required" {
				result.Status = "review_required"
			} else if result.Status == "requirements_met" {
				result.Status = "action_required"
			}
		}
	}
	if e.AnnualIncomeCents == nil || *e.AnnualIncomeCents < 0 {
		result.Findings = append(result.Findings, Finding{Rule: Rule{ID: "TX-INCOME", Citation: "Texas HSC 437.001(2-b)(B)", Source: "https://tcss.legis.texas.gov/docs/HS/htm/HS.437.htm", Severity: "action_required"}, Message: "Provide complete annual gross income, including sales outside the platform."})
		if result.Status == "requirements_met" {
			result.Status = "action_required"
		}
	} else if *e.AnnualIncomeCents > 15000000 {
		result.Findings = append(result.Findings, Finding{Rule: Rule{ID: "TX-INCOME", Citation: "Texas HSC 437.001(2-b)(B)", Source: "https://tcss.legis.texas.gov/docs/HS/htm/HS.437.htm", Severity: "review_required"}, Message: "Verify the current inflation-adjusted threshold with DSHS."})
		result.Status = "review_required"
	}

	return result
}
