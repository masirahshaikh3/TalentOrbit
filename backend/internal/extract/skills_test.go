package extract

import (
	"strings"
	"testing"
)

func TestExtractRecognisesSkillsFromProse(t *testing.T) {
	text := `Senior Backend Engineer
Acme Corp, 2020 - present

Built REST APIs in Go and PostgreSQL. Deployed with Docker and Kubernetes
on AWS. Wrote batch jobs with Python and Apache Airflow.`

	got := NewDictionary().Extract(text)
	want := map[string]bool{
		"Go": true, "PostgreSQL": true, "Docker": true, "Kubernetes": true,
		"AWS": true, "Python": true, "Airflow": true, "REST APIs": true,
	}
	for _, name := range got {
		delete(want, name)
	}
	if len(want) > 0 {
		t.Fatalf("missing skills %v; got %v", keysOf(want), got)
	}
}

func TestExtractReadsSkillsLists(t *testing.T) {
	text := `Skills: TypeScript, React, Node.js, GraphQL, Jest, Cypress`

	got := NewDictionary().Extract(text)
	for _, name := range []string{"TypeScript", "React", "Node.js", "GraphQL", "Jest", "Cypress"} {
		if !contains(got, name) {
			t.Errorf("expected %q in %v", name, got)
		}
	}
}

func TestExtractIgnoresOrdinaryEnglish(t *testing.T) {
	text := `I go to the market every day and express my gratitude to the team
that helped me react calmly to the spring announcement.`

	got := NewDictionary().Extract(text)
	for _, name := range got {
		if name == "Go" || name == "Express" || name == "React" || name == "Spring Boot" {
			t.Errorf("ambiguous skill %q matched prose: %v", name, got)
		}
	}
}

func TestExtractKeepsAmbiguousSkillsOnSkillLines(t *testing.T) {
	text := `Languages: Go, Python, Rust`

	got := NewDictionary().Extract(text)
	if !contains(got, "Go") {
		t.Fatalf("expected Go on a list line, got %v", got)
	}
	if !contains(got, "Python") || !contains(got, "Rust") {
		t.Fatalf("expected the rest of the list, got %v", got)
	}
}

func TestExtractDoesNotMatchSubstrings(t *testing.T) {
	text := `Worked with Golang containers and CSS grids, plus Java services
and Node.js tooling. The JavaScript suite covered HTML pages.`

	got := NewDictionary().Extract(text)
	// "golang" must register Go without needing the bare word, and substrings
	// must not leak: "css" inside "scss", "c" inside "css".
	for _, name := range []string{"Go", "CSS", "Java", "Node.js", "JavaScript", "HTML"} {
		if !contains(got, name) {
			t.Errorf("expected %q in %v", name, got)
		}
	}
	for _, name := range got {
		if name == "C" {
			t.Errorf("bare C matched inside another word: %v", got)
		}
	}
}

func TestExtractIsDeterministicAndDeduplicated(t *testing.T) {
	text := `Python, Python, PYTHON
Python developer using python daily.`

	first := NewDictionary().Extract(text)
	second := NewDictionary().Extract(text)

	count := 0
	for _, name := range first {
		if name == "Python" {
			count++
		}
	}
	if count != 1 {
		t.Fatalf("Python appears %d times: %v", count, first)
	}
	if strings.Join(first, ",") != strings.Join(second, ",") {
		t.Fatalf("not deterministic: %v vs %v", first, second)
	}
}

func TestExtractReturnsSortedNames(t *testing.T) {
	got := NewDictionary().Extract("Kafka, AWS, Docker, MongoDB")
	for i := 1; i < len(got); i++ {
		if got[i-1] > got[i] {
			t.Fatalf("not sorted: %v", got)
		}
	}
}

func TestExtractFromEmptyText(t *testing.T) {
	if got := NewDictionary().Extract("nothing to see here"); len(got) != 0 {
		t.Fatalf("expected no skills, got %v", got)
	}
}

func TestHasTokenBoundaries(t *testing.T) {
	cases := []struct {
		hay, needle string
		want        bool
	}{
		{"use go now", "go", true},
		{"golang is great", "go", false},
		{"css grid", "css", true},
		{"scss files", "css", false},
		{"c++ developer", "c++", true},
		{"node.js api", "node.js", true},
		{"nodejs api", "node.js", false},
		{"react-native app", "react", true},
	}
	for _, c := range cases {
		if got := hasToken(c.hay, c.needle); got != c.want {
			t.Errorf("hasToken(%q, %q) = %v, want %v", c.hay, c.needle, got, c.want)
		}
	}
}

func TestIsSkillListLine(t *testing.T) {
	if !isSkillListLine("go, python, rust") {
		t.Error("comma list should count")
	}
	if isSkillListLine("I write go code daily for the team") {
		t.Error("prose should not count")
	}
}

func contains(values []string, target string) bool {
	for _, value := range values {
		if value == target {
			return true
		}
	}
	return false
}

func keysOf(set map[string]bool) []string {
	out := make([]string, 0, len(set))
	for key := range set {
		out = append(out, key)
	}
	return out
}
