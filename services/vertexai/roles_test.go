package vertexai

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/modfin/bellman/models/gen"
	"github.com/modfin/bellman/prompt"
)

type captureTransport struct {
	body []byte
}

func (c *captureTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	var err error
	if c.body, err = io.ReadAll(r.Body); err != nil {
		return nil, err
	}
	return bodyTransport{body: textChunk}.RoundTrip(r)
}

func sentContents(t *testing.T, history ...prompt.Prompt) []genRequestContent {
	t.Helper()
	transport := &captureTransport{}
	g := &generator{
		google: &Google{
			config: GoogleConfig{Project: "test-project", Region: "eu"},
			client: &http.Client{Transport: transport},
		},
		request: gen.Request{Model: gen.Model{Name: "gemini-test"}, SystemPrompt: "system", Stream: true},
	}
	resp, _, err := g.prompt(history...)
	if err != nil {
		t.Fatalf("prompt: %v", err)
	}
	resp.Body.Close()
	var sent genRequest
	if err := json.Unmarshal(transport.body, &sent); err != nil {
		t.Fatalf("request body: %v", err)
	}
	return sent.Contents
}

func contentShape(c genRequestContent) string {
	kinds := make([]string, 0, len(c.Parts))
	for _, p := range c.Parts {
		switch {
		case p.FunctionCall != nil:
			kinds = append(kinds, "call:"+p.FunctionCall.Name)
		case p.FunctionResponse != nil:
			kinds = append(kinds, "response:"+p.FunctionResponse.Name)
		case p.Thought:
			kinds = append(kinds, "thought")
		default:
			kinds = append(kinds, "text")
		}
	}
	return c.Role + "[" + strings.Join(kinds, " ") + "]"
}

func TestRequestSendsOnlyGeminiRoles(t *testing.T) {
	contents := sentContents(t,
		prompt.AsUser("question"),
		prompt.Prompt{Role: prompt.ThinkingRole, Thinking: &prompt.ThinkingContent{Text: "thinking"}, Replay: []byte("sig")},
		prompt.AsAssistant("looking it up"),
		prompt.AsToolCall("1", "a", []byte(`{}`)),
		prompt.AsToolCall("2", "b", []byte(`{}`)),
		prompt.AsToolResponse("1", "a", "result a"),
		prompt.AsToolResponse("2", "b", "result b"),
		prompt.AsUser("budget notice"),
		prompt.AsAssistant("answer"),
		prompt.Prompt{Role: "system", Text: "stored system prompt"},
		prompt.AsUser("follow-up"),
	)
	got := make([]string, 0, len(contents))
	for i, c := range contents {
		if c.Role != "user" && c.Role != "model" {
			t.Errorf("contents[%d] has role %q, want user or model", i, c.Role)
		}
		got = append(got, contentShape(c))
	}
	want := []string{
		"user[text]",
		"model[thought text call:a call:b]",
		"user[response:a response:b]",
		"user[text]",
		"model[text]",
		"user[text text]",
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("contents:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

func TestRequestEndingInToolResponse(t *testing.T) {
	contents := sentContents(t,
		prompt.AsUser("question"),
		prompt.AsToolCall("1", "a", []byte(`{}`)),
		prompt.AsToolResponse("1", "a", "result"),
	)
	if got := contentShape(contents[len(contents)-1]); got != "user[response:a]" {
		t.Fatalf("last content = %s, want user[response:a]", got)
	}
}
