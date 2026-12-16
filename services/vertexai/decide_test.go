package vertexai

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/modfin/bellman/models/decide"
)

type roundTrip func(*http.Request) (*http.Response, error)

func (f roundTrip) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func decideAgainst(t *testing.T, region string, model decide.Model, body string, state ...decide.Part) (*decide.Response, *http.Request, string, error) {
	t.Helper()
	var sent *http.Request
	var sentBody string
	g := &Google{
		config: GoogleConfig{Project: "my-project", Region: region},
		client: &http.Client{Transport: roundTrip(func(r *http.Request) (*http.Response, error) {
			b, _ := io.ReadAll(r.Body)
			sent, sentBody = r, string(b)
			return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body)), Header: http.Header{}}, nil
		})},
	}
	if len(state) == 0 {
		state = []decide.Part{decide.Text("I was charged twice")}
	}
	res, err := g.Decide(decide.NewRequest(context.Background(), model, state...).Ask(
		decide.Predicate("refund", "Refund?").WithCriteria("money back", ""),
		decide.Choice("department", "Team?", decide.NewOption("billing", "money"), decide.NewOption("other", "")),
		decide.Score("urgency", "Urgency?", decide.NewLevel("low", ""), decide.NewLevel("high", "today")),
	))
	return res, sent, sentBody, err
}

const decisionOK = `{
	"answers": {
		"refund": {"type": "noul", "noul": 0.93, "confidence": 0.93},
		"department": {"type": "choice", "choice": "billing", "probabilities": {"billing": 0.8, "other": 0.2}, "confidence": 0.8},
		"urgency": {"type": "score", "score": 0.7, "probabilities": {"0": 0.3, "1": 0.7}, "legend": {"0": "low", "1": "high: today"}, "confidence": 0.6}
	},
	"usage": {"total_input_tokens": 40, "total_output_tokens": 0, "total_tokens": 40}
}`

func TestDecideLocations(t *testing.T) {
	withRegion := DecideModel_gemini_decision_2
	withRegion.Config = map[string]any{"region": "us"}

	tests := []struct {
		region string
		model  decide.Model
		want   string
	}{
		{"global", DecideModel_gemini_decision_2, "https://aiplatform.googleapis.com/v1beta1/projects/my-project/locations/global/decisions"},
		{"eu", DecideModel_gemini_decision_2, "https://aiplatform.eu.rep.googleapis.com/v1beta1/projects/my-project/locations/eu/decisions"},
		{"us", DecideModel_gemini_decision_2, "https://aiplatform.us.rep.googleapis.com/v1beta1/projects/my-project/locations/us/decisions"},
		{"europe-north1", DecideModel_gemini_decision_2, "https://aiplatform.eu.rep.googleapis.com/v1beta1/projects/my-project/locations/eu/decisions"},
		{"us-central1", DecideModel_gemini_decision_2, "https://aiplatform.us.rep.googleapis.com/v1beta1/projects/my-project/locations/us/decisions"},
		{"asia-east1", withRegion, "https://aiplatform.us.rep.googleapis.com/v1beta1/projects/my-project/locations/us/decisions"},
	}
	for _, tt := range tests {
		_, sent, _, err := decideAgainst(t, tt.region, tt.model, decisionOK)
		if err != nil {
			t.Fatalf("%s: %v", tt.region, err)
		}
		if got := sent.URL.String(); got != tt.want {
			t.Errorf("%s: url = %s, want %s", tt.region, got, tt.want)
		}
	}

	for _, region := range []string{"asia-east1", "eu.evil.com/x", "neu"} {
		if _, sent, _, err := decideAgainst(t, region, DecideModel_gemini_decision_2, decisionOK); err == nil || sent != nil {
			t.Errorf("%s: expected an error before any request, got %v", region, err)
		}
	}
}

func TestApiHost(t *testing.T) {
	for region, want := range map[string]string{
		"global":        "aiplatform.googleapis.com",
		"eu":            "aiplatform.eu.rep.googleapis.com",
		"us":            "aiplatform.us.rep.googleapis.com",
		"europe-north1": "europe-north1-aiplatform.googleapis.com",
	} {
		if !regionPattern.MatchString(region) {
			t.Errorf("region %q rejected", region)
		}
		if got := apiHost(region); got != want {
			t.Errorf("apiHost(%q) = %s, want %s", region, got, want)
		}
	}
	for _, region := range []string{"", "neu", "eu.evil.com", "global/x", "europe-north1.evil.com"} {
		if regionPattern.MatchString(region) {
			t.Errorf("region %q accepted", region)
		}
	}
}

func TestDecideRequestAndResponse(t *testing.T) {
	res, _, body, err := decideAgainst(t, "eu", DecideModel_gemini_decision_2, decisionOK)
	if err != nil {
		t.Fatal(err)
	}
	want := `{"model":"gemini-decision-2","input":"I was charged twice","questions":{` +
		`"department":{"type":"choice","instructions":"Team?","criteria":{"billing":"money","other":""}},` +
		`"refund":{"type":"noul","instructions":"Refund?\nTrue when: money back"},` +
		`"urgency":{"type":"score","instructions":"Urgency?","criteria":["low","high: today"]}}}`
	if body != want {
		t.Fatalf("request body\n got %s\nwant %s", body, want)
	}

	if p, err := res.Probability("refund"); err != nil || p != 0.93 {
		t.Fatalf("Probability() = %v, %v", p, err)
	}
	if a := res.Answers["department"]; a.Choice != "billing" || a.Probabilities["other"] != 0.2 || a.Confidence != 0.8 {
		t.Fatalf("choice = %+v", a)
	}
	if a := res.Answers["urgency"]; a.Score != 0.7 || a.LevelProbability(1) != 0.7 || a.Level() != 1 {
		t.Fatalf("score = %+v", a)
	}
	if m := res.Metadata; m.InputTokens != 40 || m.TotalTokens != 40 || m.Model != "VertexAI/gemini-decision-2" {
		t.Fatalf("metadata = %+v", m)
	}
}

func TestDecideImageInput(t *testing.T) {
	_, _, body, err := decideAgainst(t, "global", DecideModel_gemini_decision_2, decisionOK,
		decide.Text("look"), decide.Image("image/png", []byte{1, 2, 3}))
	if err != nil {
		t.Fatal(err)
	}
	var req struct {
		Input json.RawMessage `json:"input"`
	}
	if err := json.Unmarshal([]byte(body), &req); err != nil {
		t.Fatal(err)
	}
	if got, want := string(req.Input), `[{"type":"text","text":"look"},{"type":"image","mime_type":"image/png","data":"AQID"}]`; got != want {
		t.Fatalf("input = %s, want %s", got, want)
	}
}

func TestDecideBlocked(t *testing.T) {
	res, _, _, err := decideAgainst(t, "global", DecideModel_gemini_decision_2,
		`{"prompt_feedback": {"block_reason": "safety", "block_reason_message": "nope"}}`)
	if err != nil {
		t.Fatal(err)
	}
	if a := res.Answers["department"]; !a.Refused || a.Type != decide.TypeChoice {
		t.Fatalf("expected refused choice, got %+v", a)
	}
	if res.Metadata.Other["block_reason"] != "safety" {
		t.Fatalf("metadata = %+v", res.Metadata)
	}
}

func TestDecideBadResponses(t *testing.T) {
	for want, body := range map[string]string{
		`no answer for question "department"`: `{"answers": {"refund": {"type": "noul", "noul": 0.9}}}`,
		`has type "score"`: `{"answers": {
			"refund": {"type": "score", "score": 1},
			"department": {"type": "choice", "choice": "billing"},
			"urgency": {"type": "score", "score": 1}}}`,
	} {
		if _, _, _, err := decideAgainst(t, "global", DecideModel_gemini_decision_2, body); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("expected error containing %q, got %v", want, err)
		}
	}
}
