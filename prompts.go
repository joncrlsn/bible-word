package main

import (
	"embed"
	"encoding/json"
	"fmt"
	"net/http"
	"path"
	"regexp"
	"sort"
	"strings"
)

//go:embed prompts/*.txt
var promptFS embed.FS

// PromptStore holds the embedded prompt templates
type PromptStore struct {
	templates map[string]string // name -> template text
}

// NewPromptStore loads all embedded prompt templates
func NewPromptStore() *PromptStore {
	store := &PromptStore{templates: make(map[string]string)}

	entries, err := promptFS.ReadDir("prompts")
	if err != nil {
		fmt.Printf("Error reading embedded prompts: %v\n", err)
		return store
	}

	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".txt") {
			continue
		}
		data, err := promptFS.ReadFile(path.Join("prompts", entry.Name()))
		if err != nil {
			fmt.Printf("Error reading template %s: %v\n", entry.Name(), err)
			continue
		}
		name := strings.TrimSuffix(entry.Name(), ".txt")
		store.templates[name] = string(data)
	}

	return store
}

// templateOrder defines the dropdown display order
var templateOrder = []string{"greek-nt", "hebrew-ot", "greek-ot", "english"}

// List returns template names in templateOrder; unknown templates sort
// alphabetically after the known ones
func (s *PromptStore) List() []string {
	names := make([]string, 0, len(s.templates))
	for name := range s.templates {
		names = append(names, name)
	}
	rank := func(name string) int {
		for i, n := range templateOrder {
			if n == name {
				return i
			}
		}
		return len(templateOrder)
	}
	sort.Slice(names, func(i, j int) bool {
		ri, rj := rank(names[i]), rank(names[j])
		if ri != rj {
			return ri < rj
		}
		return names[i] < names[j]
	})
	return names
}

var whitespaceRegex = regexp.MustCompile(`\s+`)

// answerFormatInstruction is appended to every prompt sent to Parallel to
// keep the response consistently formatted as markdown
const answerFormatInstruction = " Format your entire response in markdown: render the three numbered sections as '## ' headings, answer each question as a '- ' bullet, use **bold** for key terms and important words, and separate each section with a blank line."

// substitute replaces {{REF}}, {{WORD}}, and {{TRANS}} placeholders
func substitute(tmpl, ref, word, trans string) string {
	prompt := strings.ReplaceAll(tmpl, "{{REF}}", ref)
	prompt = strings.ReplaceAll(prompt, "{{WORD}}", word)
	prompt = strings.ReplaceAll(prompt, "{{TRANS}}", trans)
	return prompt
}

// BuildPrompt substitutes {{REF}}, {{WORD}}, and {{TRANS}} placeholders and
// collapses all whitespace to single spaces (matching bible-word.sh behavior).
// The Parallel formatting instruction is NOT included; callers that submit
// to Parallel append answerFormatInstruction themselves.
func (s *PromptStore) BuildPrompt(template, ref, word, trans string) (string, error) {
	tmpl, ok := s.templates[template]
	if !ok {
		return "", fmt.Errorf("no template '%s'. Available: %s", template, strings.Join(s.List(), ", "))
	}

	prompt := substitute(tmpl, ref, word, trans)

	return whitespaceRegex.ReplaceAllString(strings.TrimSpace(prompt), " "), nil
}

// BuildDisplayPrompt substitutes the same placeholders but preserves the
// template's line breaks for human-readable display. No formatting
// instruction is appended.
func (s *PromptStore) BuildDisplayPrompt(template, ref, word, trans string) (string, error) {
	tmpl, ok := s.templates[template]
	if !ok {
		return "", fmt.Errorf("no template '%s'. Available: %s", template, strings.Join(s.List(), ", "))
	}

	return strings.TrimSpace(substitute(tmpl, ref, word, trans)), nil
}

// templateLabels maps template names to user-friendly display names
var templateLabels = map[string]string{
	"english":   "English",
	"greek-nt":  "Greek NT",
	"greek-ot":  "Greek OT (LXX)",
	"hebrew-ot": "Hebrew OT",
}

// Label returns the display name for a template
func (s *PromptStore) Label(name string) string {
	if label, ok := templateLabels[name]; ok {
		return label
	}
	return name
}

// GetTemplates handles GET /api/v1/templates
func (s *PromptStore) GetTemplates(w http.ResponseWriter, r *http.Request) {
	type TemplateInfo struct {
		Name  string `json:"name"`
		Label string `json:"label"`
	}
	templates := make([]TemplateInfo, 0)
	for _, name := range s.List() {
		templates = append(templates, TemplateInfo{Name: name, Label: s.Label(name)})
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"templates": templates,
	})
}
