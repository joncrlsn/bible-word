package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/microcosm-cc/bluemonday"
	"github.com/yuin/goldmark"
)

const parallelURL = "https://api.parallel.ai/v1/responses"

// AskRequest is the POST /api/v1/ask request body
type AskRequest struct {
	Template     string `json:"template"`
	Ref          string `json:"ref"`
	Word         string `json:"word"`
	Effort       string `json:"effort"`       // low|medium|high (default low)
	Translation  string `json:"translation"`  // default KJV
	Raw          bool   `json:"raw"`          // return full JSON response
}

// Citation is a source URL annotation
type Citation struct {
	Title string `json:"title"`
	URL   string `json:"url"`
}

// AskResponse is the POST /api/v1/ask response body
type AskResponse struct {
	Prompt     string          `json:"prompt"`      // the built prompt, minus the formatting instruction
	Answer     string          `json:"answer"`      // markdown source
	AnswerHTML string          `json:"answer_html"` // rendered, sanitized HTML
	Citations  []Citation      `json:"citations"`
	Raw        json.RawMessage `json:"raw,omitempty"`
}

var (
	// numberedItemRegex matches a numbered list marker at the start of a line
	// ("1. " or "1) "). It is only applied at line start so prose like
	// "verse 1." is never touched; matches are rewritten to "- " bullets.
	numberedItemRegex = regexp.MustCompile(`(?m)^\d{1,3}[.)]\s+`)
)

// ensureSectionBreaks inserts a blank line before each top-level list item
// ("- " or "* " at the start of a line) so dash sections are visually
// separated. Indented sub-items are left alone.
func ensureSectionBreaks(s string) string {
	lines := strings.Split(s, "\n")
	out := make([]string, 0, len(lines)+8)
	for _, ln := range lines {
		isItem := strings.HasPrefix(ln, "- ") || strings.HasPrefix(ln, "* ")
		if isItem && len(out) > 0 && strings.TrimSpace(out[len(out)-1]) != "" {
			out = append(out, "")
		}
		out = append(out, ln)
	}
	return strings.Join(out, "\n")
}

// askCost weights each effort level against the daily cap, approximating
// Parallel's per-effort pricing (low ~$0.01, medium ~$0.05, high ~$0.25).
var askCost = map[string]int{"low": 1, "medium": 5, "high": 15}

// dailyAskLimit caps total weighted Parallel API usage per UTC day across
// all users. /api/v1/prompt is unaffected since it never calls Parallel.
const dailyAskLimit = 100

var askCounter = struct {
	sync.Mutex
	day   string
	count int
}{}

// allowAsk adds cost to the daily counter and returns false if it would
// exceed the daily limit.
func allowAsk(cost int) bool {
	today := time.Now().UTC().Format("2006-01-02")
	askCounter.Lock()
	defer askCounter.Unlock()
	if askCounter.day != today {
		askCounter.day = today
		askCounter.count = 0
	}
	if askCounter.count+cost > dailyAskLimit {
		return false
	}
	askCounter.count += cost
	return true
}

// AskParallel handles POST /api/v1/ask - builds the prompt from a template and
// submits it to the Parallel Responses API
func AskParallel(prompts *PromptStore, w http.ResponseWriter, r *http.Request) {
	var req AskRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid JSON body", http.StatusBadRequest)
		return
	}

	if req.Template == "" || req.Ref == "" || req.Word == "" {
		http.Error(w, "template, ref, and word are required", http.StatusBadRequest)
		return
	}

	if req.Effort == "" {
		req.Effort = "low"
	}
	switch req.Effort {
	case "low", "medium", "high":
	default:
		http.Error(w, "effort must be low, medium, or high", http.StatusBadRequest)
		return
	}

	if req.Translation == "" {
		req.Translation = "KJV"
	}

	if err := validateRefForTemplate(req.Template, req.Ref); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	prompt, err := prompts.BuildPrompt(req.Template, req.Ref, req.Word, req.Translation)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	prompt += answerFormatInstruction
	// The response shows the prompt without the appended formatting
	// instruction, which is an implementation detail of the API call, and
	// with the template's original line breaks preserved for readability.
	displayPrompt, err := prompts.BuildDisplayPrompt(req.Template, req.Ref, req.Word, req.Translation)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if !allowAsk(askCost[req.Effort]) {
		http.Error(w, "Daily Parallel usage limit reached — try again tomorrow", http.StatusTooManyRequests)
		return
	}

	key, err := getParallelKey()
	if err != nil {
		http.Error(w, "API key not configured", http.StatusInternalServerError)
		return
	}

	respBody, statusCode, err := callParallelAPI(key, prompt, req.Effort)
	if err != nil {
		http.Error(w, fmt.Sprintf("Parallel API request failed: %v", err), http.StatusBadGateway)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	if req.Raw {
		w.WriteHeader(statusCode)
		json.NewEncoder(w).Encode(AskResponse{Prompt: displayPrompt, Raw: respBody})
		return
	}

	answer, citations, err := parseParallelResponse(respBody)
	if err != nil {
		// Surface API-level errors
		w.WriteHeader(statusCode)
		w.Write(respBody)
		return
	}

	json.NewEncoder(w).Encode(AskResponse{
		Prompt:     displayPrompt,
		Answer:     answer,
		AnswerHTML: renderMarkdown(answer),
		Citations:  citations,
	})
}

// GetPrompt handles POST /api/v1/prompt - builds the prompt from a template
// without calling the AI, for use by the "search with Google" button. The
// Parallel-specific formatting instruction is never added to this prompt.
func GetPrompt(prompts *PromptStore, w http.ResponseWriter, r *http.Request) {
	var req AskRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid JSON body", http.StatusBadRequest)
		return
	}

	if req.Template == "" || req.Ref == "" || req.Word == "" {
		http.Error(w, "template, ref, and word are required", http.StatusBadRequest)
		return
	}
	if req.Translation == "" {
		req.Translation = "KJV"
	}
	if err := validateRefForTemplate(req.Template, req.Ref); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	prompt, err := prompts.BuildPrompt(req.Template, req.Ref, req.Word, req.Translation)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	// Leading "Title = ..." line lets Google AI Mode title the chat after it
	prompt = fmt.Sprintf("Title: %s %s\n\n%s", req.Ref, req.Word, prompt)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"prompt": prompt,
	})
}

// callParallelAPI POSTs the prompt to the Parallel Responses API
func callParallelAPI(key, prompt, effort string) ([]byte, int, error) {
	body, err := json.Marshal(map[string]interface{}{
		"model":   "parallel",
		"input":   prompt,
		"reasoning": map[string]string{
			"effort": effort,
		},
	})
	if err != nil {
		return nil, 0, err
	}

	req, err := http.NewRequest(http.MethodPost, parallelURL, bytes.NewReader(body))
	if err != nil {
		return nil, 0, err
	}
	req.Header.Set("Authorization", "Bearer "+key)
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: 180 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, 0, err
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, 0, err
	}

	return respBody, resp.StatusCode, nil
}

// urlAnnotation is a url_citation annotation. Parallel sets start_index/end_index
// to span the entire response text, so they can't be used for inline linking —
// the [n] markers in the text are Parallel's internal numbering and are stripped.
type urlAnnotation struct {
	URL   string `json:"url"`
	Title string `json:"title"`
}

// parallelResponse mirrors the relevant parts of the Parallel Responses API output
type parallelResponse struct {
	Error *struct {
		Message string `json:"message"`
	} `json:"error"`
	Output []struct {
		Type    string `json:"type"`
		Content []struct {
			Type        string          `json:"type"`
			Text        string          `json:"text"`
			Annotations []urlAnnotation `json:"annotations"`
		} `json:"content"`
	} `json:"output"`
}

// parseParallelResponse extracts the answer text and url_citation annotations,
// mirroring the python parsing in bible-word.sh. Parallel's [n] citation
// markers reference internal retrieval results that aren't exposed, so they
// are stripped; the annotation URLs become the Sources list.
func parseParallelResponse(body []byte) (string, []Citation, error) {
	var data parallelResponse
	if err := json.Unmarshal(body, &data); err != nil {
		return "", nil, err
	}

	if data.Error != nil {
		return "", nil, fmt.Errorf("API error: %s", data.Error.Message)
	}

	var markdown strings.Builder
	var citations []Citation
	seen := make(map[string]bool)

	for _, item := range data.Output {
		if item.Type != "message" {
			continue
		}
		for _, content := range item.Content {
			if content.Type != "output_text" || content.Text == "" {
				continue
			}

			markdown.WriteString(stripCitationMarkers(content.Text))

			for _, ann := range content.Annotations {
				if ann.URL == "" || seen[ann.URL] {
					continue
				}
				seen[ann.URL] = true
				title := strings.TrimSpace(ann.Title)
				if title == "" {
					title = ann.URL
				}
				citations = append(citations, Citation{Title: title, URL: ann.URL})
			}
		}
	}

	answer := markdown.String()
	if answer == "" {
		return "", nil, fmt.Errorf("no output_text found in response")
	}

	// Normalize numbered list markers to bullets, then guarantee a blank
	// line before each top-level section item
	answer = numberedItemRegex.ReplaceAllString(answer, "- ")
	answer = ensureSectionBreaks(answer)

	return answer, citations, nil
}

// stripCitationMarkers removes literal [n] citation markers. Markers that are
// part of a markdown link ([n](url)) are preserved.
func stripCitationMarkers(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); {
		if s[i] == '[' {
			j := i + 1
			for j < len(s) && s[j] >= '0' && s[j] <= '9' {
				j++
			}
			if j > i+1 && j < len(s) && s[j] == ']' &&
				(j+1 >= len(s) || s[j+1] != '(') {
				i = j + 1
				continue
			}
		}
		b.WriteByte(s[i])
		i++
	}
	return b.String()
}

var (
	mdRenderer   = goldmark.New()
	htmlSanitizer = bluemonday.UGCPolicy()
)

// renderMarkdown converts the answer markdown to sanitized HTML
func renderMarkdown(md string) string {
	var buf bytes.Buffer
	if err := mdRenderer.Convert([]byte(md), &buf); err != nil {
		return htmlSanitizer.Sanitize(md)
	}
	return htmlSanitizer.Sanitize(buf.String())
}
