package openai_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/modfin/bellman/models/decide"
	"github.com/modfin/bellman/services/openai"
)

func decideAgainst(t *testing.T, body string) (*decide.Response, error) {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(body))
	}))
	defer srv.Close()

	req := decide.NewRequest(context.Background(), openai.DecideModel_gpt6_luna, decide.Text("I was charged twice")).Ask(
		decide.Predicate("refund", "Is the customer asking for a refund?"),
		decide.Choice("department", "Which department should handle this?",
			decide.Option{Value: "billing"}, decide.Option{Value: "other"}),
	)
	return openai.New("").SetBaseURL(srv.URL).Decide(req)
}

func TestDecideRefusalTypeComesFromName(t *testing.T) {
	// Answers out of question order, refusal first.
	res, err := decideAgainst(t, `{"answers":[
		{"type":"refusal","name":"department"},
		{"type":"predicate","name":"refund","probability":0.9}
	]}`)
	if err != nil {
		t.Fatal(err)
	}
	if a := res.Answers["department"]; !a.Refused || a.Type != decide.TypeChoice {
		t.Fatalf("expected refused choice, got %+v", a)
	}
	if _, err := res.Choice("department"); err == nil || !strings.Contains(err.Error(), "refused") {
		t.Fatalf("expected refused error, got %v", err)
	}
}

func TestDecideRejectsMismatchedAnswerType(t *testing.T) {
	_, err := decideAgainst(t, `{"answers":[
		{"type":"predicate","name":"refund","probability":0.9},
		{"type":"score","name":"department","score":1}
	]}`)
	if err == nil || !strings.Contains(err.Error(), `has type "score"`) {
		t.Fatalf("expected type mismatch error, got %v", err)
	}
}

func TestDecideRejectsUnsupportedInputs(t *testing.T) {
	model := decide.Model{Provider: openai.Provider, Name: "gpt-6-luna"}
	levels := make([]decide.Level, 11)
	for i := range levels {
		levels[i] = decide.NewLevel("level", "")
	}
	for _, tc := range []struct {
		part     decide.Part
		question decide.Question
		wantErr  string
	}{
		{decide.Audio("audio/wav", []byte("audio")), decide.Predicate("clear", "Is it clear?"), "audio state"},
		{decide.MediaURI(decide.PartImage, "image/png", "https://example.com/img.png"), decide.Predicate("clear", "Is it clear?"), "inline images"},
		{decide.Text("Ticket"), decide.Score("urgency", "How urgent?", levels...), "at most 10 levels"},
	} {
		req := decide.NewRequest(context.Background(), model, tc.part).Ask(tc.question)
		_, err := openai.New("").SetBaseURL("://invalid").Decide(req)
		if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
			t.Errorf("expected %q, got %v", tc.wantErr, err)
		}
	}
}
