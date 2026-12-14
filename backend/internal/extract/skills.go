package extract

import (
	"sort"
	"strings"
)

// SkillExtractor turns resume text into canonical skill names. Implementations
// must be deterministic: the same text always yields the same skills in the
// same order, which is what makes extraction testable and re-runnable.
type SkillExtractor interface {
	Extract(text string) []string
}

// skillDef is one entry of the built-in taxonomy. Aliases are stored lower
// case; the canonical Name is what gets persisted and shown to the user.
type skillDef struct {
	Name    string
	Aliases []string
	// Ambiguous marks spellings that are also ordinary English words ("go",
	// "react"). They only count when they appear on a line that already
	// contains another recognised skill or looks like a comma-separated
	// skills list, which keeps prose from producing phantom skills.
	Ambiguous bool
}

// Dictionary is the rule-based SkillExtractor. It is intentionally dumb and
// offline: no network calls, no model, deterministic output. Swapping it for
// an AI-backed implementation only requires satisfying the interface.
type Dictionary struct {
	defs []skillDef
}

// NewDictionary builds the extractor with the built-in skill vocabulary.
func NewDictionary() *Dictionary {
	defs := make([]skillDef, 0, len(builtinSkills))
	for _, def := range builtinSkills {
		if len(def.Aliases) == 0 {
			def.Aliases = []string{strings.ToLower(def.Name)}
		}
		defs = append(defs, def)
	}
	return &Dictionary{defs: defs}
}

// Extract returns the canonical names of the skills it recognises, sorted
// alphabetically and free of duplicates.
func (d *Dictionary) Extract(text string) []string {
	confirmed := map[string]bool{}
	var deferred []string

	for _, line := range strings.Split(text, "\n") {
		lower := strings.ToLower(line)
		if lower == "" {
			continue
		}

		var lineHits []string
		for _, def := range d.defs {
			if def.Ambiguous {
				continue
			}
			if def.matches(lower) {
				lineHits = append(lineHits, def.Name)
			}
		}
		for _, name := range lineHits {
			confirmed[name] = true
		}

		// Ambiguous spellings need context: either a list-shaped line or a
		// line where a real skill was already recognised.
		if len(lineHits) == 0 && !isSkillListLine(lower) {
			continue
		}
		for _, def := range d.defs {
			if def.Ambiguous && def.matches(lower) {
				deferred = append(deferred, def.Name)
			}
		}
	}

	for _, name := range deferred {
		confirmed[name] = true
	}

	out := make([]string, 0, len(confirmed))
	for name := range confirmed {
		out = append(out, name)
	}
	sort.Strings(out)
	return out
}

// matches reports whether any alias of the skill appears in the lower-cased
// line as a whole token.
func (def skillDef) matches(lowerLine string) bool {
	for _, alias := range def.Aliases {
		if hasToken(lowerLine, alias) {
			return true
		}
	}
	return false
}

// isSkillListLine reports whether a line reads like a skills entry: several
// short segments separated by commas, slashes, pipes or bullets.
func isSkillListLine(lowerLine string) bool {
	segments := strings.FieldsFunc(lowerLine, func(r rune) bool {
		switch r {
		case ',', '/', '|', ';', '•', '·', '–', '—', '>':
			return true
		}
		return false
	})
	count := 0
	for _, segment := range segments {
		if strings.TrimSpace(segment) != "" {
			count++
		}
	}
	return count >= 3
}

// hasToken reports whether needle occurs in hay with alphanumeric characters
// excluded on both sides, so "go" does not match "golang" and "c" does not
// match "css".
func hasToken(hay, needle string) bool {
	if needle == "" {
		return false
	}
	for offset := 0; offset <= len(hay)-len(needle); {
		idx := strings.Index(hay[offset:], needle)
		if idx < 0 {
			return false
		}
		start := offset + idx
		end := start + len(needle)
		if isBoundary(hay, start-1) && isBoundary(hay, end) {
			return true
		}
		offset = start + 1
	}
	return false
}

func isBoundary(s string, i int) bool {
	if i < 0 || i >= len(s) {
		return true
	}
	c := s[i]
	alnum := (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') || c >= 0x80
	return !alnum
}
