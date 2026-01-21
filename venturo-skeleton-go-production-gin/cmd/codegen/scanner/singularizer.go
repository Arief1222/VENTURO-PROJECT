package scanner

import "strings"

// SingularizationRules handles conversion from plural to singular table names
type SingularizationRules struct {
	irregulars map[string]string
	rules      []SingularRule
}

type SingularRule struct {
	suffix      string
	replacement string
}

func NewSingularizationRules() *SingularizationRules {
	return &SingularizationRules{
		// Irregular plurals (most important!)
		irregulars: map[string]string{
			"categories": "category",
			"companies":  "company",
			"people":     "person",
			"children":   "child",
			"men":        "man",
			"women":      "woman",
			"teeth":      "tooth",
			"feet":       "foot",
			"mice":       "mouse",
			"geese":      "goose",
			"activities": "activity",
			"cities":     "city",
			"countries":  "country",
		},

		// Regular rules (applied in order)
		rules: []SingularRule{
			{"ies", "y"},   // categories → category, companies → company
			{"ves", "f"},   // leaves → leaf, knives → knife
			{"oes", "o"},   // heroes → hero, potatoes → potato
			{"ses", "s"},   // buses → bus, classes → class
			{"ches", "ch"}, // branches → branch
			{"shes", "sh"}, // dishes → dish
			{"xes", "x"},   // boxes → box
			{"zes", "z"},   // mazes → maze
			{"s", ""},      // products → product, orders → order
		},
	}
}

func (sr *SingularizationRules) Singularize(plural string) string {
	plural = strings.ToLower(plural)

	// Check irregular first
	if singular, exists := sr.irregulars[plural]; exists {
		return singular
	}

	// Apply regular rules
	for _, rule := range sr.rules {
		if strings.HasSuffix(plural, rule.suffix) {
			return plural[:len(plural)-len(rule.suffix)] + rule.replacement
		}
	}

	// Fallback: return as-is
	return plural
}

func (sr *SingularizationRules) Pluralize(singular string) string {
	singular = strings.ToLower(singular)

	// Check reverse irregular mappings
	for plural, sing := range sr.irregulars {
		if sing == singular {
			return plural
		}
	}

	// Simple pluralization rules (reverse of singularization)
	if strings.HasSuffix(singular, "y") {
		return singular[:len(singular)-1] + "ies"
	}
	if strings.HasSuffix(singular, "s") || strings.HasSuffix(singular, "sh") ||
		strings.HasSuffix(singular, "ch") || strings.HasSuffix(singular, "x") ||
		strings.HasSuffix(singular, "z") {
		return singular + "es"
	}
	if strings.HasSuffix(singular, "f") {
		return singular[:len(singular)-1] + "ves"
	}

	// Default: add 's'
	return singular + "s"
}
