package doctor

type RecommendationEngine struct{}

func NewRecommendationEngine() *RecommendationEngine {
	return &RecommendationEngine{}
}

func (r *RecommendationEngine) Generate(findings []Finding, drift *DriftSummary) []Recommendation {
	var recs []Recommendation

	// Base rules from Findings
	for _, f := range findings {
		if f.Recommendation != nil {
			recs = append(recs, *f.Recommendation)
		}
	}

	// Base rules from Drift
	for _, item := range drift.Items {
		switch item.Type {
		case DriftRemoved:
			recs = append(recs, Recommendation{
				Action:  "Restore missing " + item.Category + " " + item.Name,
				Command: "devsnap restore --plugin " + item.Name,
			})
		case DriftAdded:
			recs = append(recs, Recommendation{
				Action: "Review unexpectedly added " + item.Category + " " + item.Name,
			})
		case DriftModified:
			recs = append(recs, Recommendation{
				Action: "Reconcile version drift in " + item.Category + " " + item.Name,
			})
		}
	}

	// Deduplicate
	seen := make(map[string]bool)
	var final []Recommendation
	for _, r := range recs {
		if !seen[r.Action] {
			seen[r.Action] = true
			final = append(final, r)
		}
	}

	return final
}
