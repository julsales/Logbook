package ai

import "slices"

// Language lists are conservative subsets explicitly named by the family docs.
// Gemma's aggregate multilingual claim and Mistral's README do not establish
// per-language proficiency, so their per-language support stays unverified.
func supportsLanguage(entry CatalogEntry, language string) bool {
	return slices.Contains(entry.Languages, language)
}
func modelLanguageFit(entry CatalogEntry, language string) string {
	if language == "" {
		return ""
	}
	if supportsLanguage(entry, language) {
		return languageName(language) + ": documented support"
	}
	return languageName(language) + ": support not documented"
}
func sortCatalogForLanguage(entries []CatalogEntry, language string) {
	sortCatalog(entries)
	if language == "" {
		return
	}
	slices.SortStableFunc(entries, func(a, b CatalogEntry) int {
		if supportsLanguage(a, language) == supportsLanguage(b, language) {
			return 0
		}
		if supportsLanguage(a, language) {
			return -1
		}
		return 1
	})
}
