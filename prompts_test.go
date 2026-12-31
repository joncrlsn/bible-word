package main

import (
	"strings"
	"testing"
)

func TestBuildPrompt(t *testing.T) {
	store := NewPromptStore()

	prompt, err := store.BuildPrompt("english", "John 3:16", "loved", "WEB")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(prompt, "John 3:16") || !strings.Contains(prompt, "loved") || !strings.Contains(prompt, "WEB") {
		t.Errorf("placeholders not substituted: %s", prompt)
	}
	if strings.Contains(prompt, answerFormatInstruction) {
		t.Error("format instruction should not be in built prompt; AskParallel appends it")
	}
	if strings.Contains(prompt, "{{") {
		t.Error("unsubstituted placeholder remains")
	}
	if strings.ContainsAny(prompt, "\n\t") {
		t.Error("whitespace not collapsed")
	}
}

func TestBuildDisplayPrompt(t *testing.T) {
	store := NewPromptStore()

	prompt, err := store.BuildDisplayPrompt("greek-nt", "John 3:16", "loved", "KJV")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(prompt, "John 3:16") || !strings.Contains(prompt, "loved") || !strings.Contains(prompt, "KJV") {
		t.Errorf("placeholders not substituted: %s", prompt)
	}
	if strings.Contains(prompt, answerFormatInstruction) {
		t.Error("format instruction should not be in display prompt")
	}
	if strings.Contains(prompt, "{{") {
		t.Error("unsubstituted placeholder remains")
	}
	if !strings.Contains(prompt, "\n") {
		t.Error("line breaks not preserved")
	}
}

func TestBuildPromptUnknownTemplate(t *testing.T) {
	store := NewPromptStore()
	if _, err := store.BuildPrompt("nonexistent", "a", "b", "c"); err == nil {
		t.Error("expected error for unknown template")
	}
}
