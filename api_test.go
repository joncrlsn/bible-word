package main

import (
	"strings"
	"testing"
	"time"
)

func TestParseParallelResponse(t *testing.T) {
	// Mirrors real Parallel output: annotations span the whole text and the
	// answer contains internal [n] markers that must be stripped.
	body := `{
		"output": [{
			"type": "message",
			"content": [{
				"type": "output_text",
				"text": "The word **mercy**[2] is uncountable.[80][81] See also [10].",
				"annotations": [
					{"type":"url_citation","url":"https://a.example","title":"Site A","start_index":0,"end_index":999},
					{"type":"url_citation","url":"https://b.example","title":"Site B","start_index":0,"end_index":999},
					{"type":"url_citation","url":"https://a.example","title":"Site A dup","start_index":0,"end_index":999}
				]
			}]
		}]
	}`

	md, citations, err := parseParallelResponse([]byte(body))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if strings.Contains(md, "[") {
		t.Errorf("citation markers not stripped: %s", md)
	}
	if !strings.Contains(md, "**mercy**") {
		t.Errorf("markdown content lost: %s", md)
	}

	if len(citations) != 2 {
		t.Fatalf("expected 2 deduped citations, got %d: %+v", len(citations), citations)
	}
	if citations[0].URL != "https://a.example" || citations[1].URL != "https://b.example" {
		t.Errorf("unexpected citation order: %+v", citations)
	}
}

func TestParseParallelResponsePreservesMarkdownLinks(t *testing.T) {
	body := `{
		"output": [{
			"type": "message",
			"content": [{
				"type": "output_text",
				"text": "See [the entry](https://dict.example) for details [3].",
				"annotations": []
			}]
		}]
	}`

	md, _, err := parseParallelResponse([]byte(body))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(md, "[the entry](https://dict.example)") {
		t.Errorf("markdown link was stripped: %s", md)
	}
	if strings.Contains(md, "[3]") {
		t.Errorf("citation marker not stripped: %s", md)
	}
}

func TestParseParallelResponseTrimsTitles(t *testing.T) {
	body := `{
		"output": [{
			"type": "message",
			"content": [{
				"type": "output_text",
				"text": "Answer text.",
				"annotations": [
					{"type":"url_citation","url":"https://a.example","title":"\n  Padded Title \n "}
				]
			}]
		}]
	}`

	_, citations, err := parseParallelResponse([]byte(body))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(citations) != 1 || citations[0].Title != "Padded Title" {
		t.Errorf("title not trimmed: %+v", citations)
	}
}

func TestEnsureSectionBreaks(t *testing.T) {
	in := "Intro text.\n- First section\nsome details\n- Second section\nmore\n\n- Third section\n  - indented sub-item\n- Fourth section"
	want := "Intro text.\n\n- First section\nsome details\n\n- Second section\nmore\n\n- Third section\n  - indented sub-item\n\n- Fourth section"
	if got := ensureSectionBreaks(in); got != want {
		t.Errorf("ensureSectionBreaks mismatch:\n got: %q\nwant: %q", got, want)
	}
}

func TestParseParallelResponseNumberedItemsBecomeBullets(t *testing.T) {
	body := `{
		"output": [{
			"type": "message",
			"content": [{
				"type": "output_text",
				"text": "Intro mentioning verse 1. and chapter 2) stays inline.\n1. First section\ntext\n2) Second section\nmore",
				"annotations": []
			}]
		}]
	}`

	md, _, err := parseParallelResponse([]byte(body))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(md, "verse 1. and chapter 2) stays inline.") {
		t.Errorf("prose numbered references were mangled: %s", md)
	}
	if !strings.Contains(md, "\n- First section") || !strings.Contains(md, "\n- Second section") {
		t.Errorf("numbered items not converted to bullets:\n%s", md)
	}
	if strings.Contains(md, "\n1. ") || strings.Contains(md, "\n2) ") {
		t.Errorf("numbered markers remain:\n%s", md)
	}
}

func TestAllowAskDailyLimit(t *testing.T) {
	// Save and restore the global counter so other tests are unaffected
	askCounter.Lock()
	savedDay, savedCount := askCounter.day, askCounter.count
	askCounter.Unlock()
	defer func() {
		askCounter.Lock()
		askCounter.day, askCounter.count = savedDay, savedCount
		askCounter.Unlock()
	}()

	askCounter.Lock()
	askCounter.day, askCounter.count = time.Now().UTC().Format("2006-01-02"), dailyAskLimit-5
	askCounter.Unlock()

	if !allowAsk(5) {
		t.Fatal("expected request exactly at the daily limit to be allowed")
	}
	if allowAsk(1) {
		t.Fatal("expected request over the daily limit to be rejected")
	}
	if askCost["low"] != 1 || askCost["medium"] != 5 || askCost["high"] != 15 {
		t.Errorf("unexpected effort costs: %+v", askCost)
	}
}

func TestRenderMarkdown(t *testing.T) {
	md := "This is **bold** and a [link](https://example.com).\n\n1. one\n2. two"
	html := renderMarkdown(md)
	if !strings.Contains(html, "<strong>bold</strong>") {
		t.Errorf("bold not rendered: %s", html)
	}
	if !strings.Contains(html, `href="https://example.com"`) {
		t.Errorf("link not rendered: %s", html)
	}

	// Script tags must be sanitized away
	evil := renderMarkdown("hi <script>alert(1)</script>")
	if strings.Contains(evil, "<script>") {
		t.Errorf("script not sanitized: %s", evil)
	}
}
