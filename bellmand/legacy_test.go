package main

import (
	"testing"

	"github.com/modfin/bellman/models/gen"
)

func TestDecodeGenRequestThinking(t *testing.T) {
	tests := []struct {
		body string
		want gen.ThinkingLevel
	}{
		{`{"prompts":[]}`, ""},
		{`{"thinking_level":"high"}`, gen.ThinkingLevelHigh},
		{`{"thinking_budget":0}`, gen.ThinkingLevelNone},
		{`{"thinking_budget":1024}`, gen.ThinkingLevelLow},
		{`{"thinking_budget":5000}`, gen.ThinkingLevelMedium},
		{`{"thinking_budget":10000}`, gen.ThinkingLevelHigh},
		{`{"thinking_budget":-1}`, ""},
		{`{"thinking_budget":1024,"thinking_level":"max"}`, gen.ThinkingLevelMax},
	}
	for _, body := range []string{`{"thinking_level":"High"}`, `{"thinking_level":"medum"}`} {
		if _, err := decodeGenRequest([]byte(body)); err == nil {
			t.Errorf("decode %s: want error for unknown level", body)
		}
	}
	for _, tt := range tests {
		req, err := decodeGenRequest([]byte(tt.body))
		if err != nil {
			t.Fatalf("decode %s: %v", tt.body, err)
		}
		if req.ThinkingLevel != tt.want {
			t.Errorf("decode %s: got %q, want %q", tt.body, req.ThinkingLevel, tt.want)
		}
	}
}

func TestDecodeGenRequestPurpose(t *testing.T) {
	req, err := decodeGenRequest([]byte(`{"purpose":"report.summarize"}`))
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	if req.Purpose != "report.summarize" {
		t.Errorf("got purpose %q, want %q", req.Purpose, "report.summarize")
	}
	req, err = decodeGenRequest([]byte(`{"purpose":"Report Summary"}`))
	if err != nil {
		t.Fatalf("decode with free-form purpose: %v", err)
	}
	if req.Purpose != "Report Summary" {
		t.Errorf("got purpose %q, want %q", req.Purpose, "Report Summary")
	}
}
