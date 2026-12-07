package gemini_test

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/modfin/bellman/models/decide"
	"github.com/modfin/bellman/services/gemini"
)

func checkJSON(t *testing.T, data []byte, expected string) {
	t.Helper()
	var got, want any
	if err := json.Unmarshal(data, &got); err != nil {
		t.Errorf("invalid JSON: %v", err)
		return
	}
	if err := json.Unmarshal([]byte(expected), &want); err != nil {
		t.Errorf("invalid test fixture: %v", err)
		return
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %s\nwant %s", data, expected)
	}
}

func TestDecideMixedQuestionsAndMedia(t *testing.T) {
	const wantRequest = `{
		"model": "gemini-decision-1",
		"input": [
			{"type":"text","text":"Return request"},
			{"type":"image","mime_type":"image/png","data":"AQI="},
			{"type":"text","text":"{\"order\":42}"},
			{"type":"text","text":"\n\nSee attachments."},
			{"type":"document","mime_type":"application/pdf","data":"AwQ="},
			{"type":"audio","mime_type":"audio/wav","uri":"https://example.com/call.wav"},
			{"type":"video","mime_type":"video/mp4","data":"BQY="}
		],
		"questions": {
			"damaged":{"type":"noul","instructions":"Is the item damaged?","criteria":{"true_description":"Broken item","false_description":"Undamaged item"}},
			"queue":{"type":"choice","instructions":"Which queue?","criteria":{"billing":"Billing issues","other":""}},
			"severity":{"type":"score","instructions":"How severe?","criteria":["low","high: Fully blocked"]}
		}
	}`
	const reply = `{
		"answers":{
			"severity":{"type":"score","score":0,"probabilities":{"0":1,"1":0},"legend":{"0":"low","1":"high: Fully blocked"},"confidence":1},
			"queue":{"type":"choice","choice":"other","probabilities":{"other":0.95,"billing":0.05},"confidence":0.95},
			"damaged":{"type":"noul","noul":0.03,"confidence":0.97}
		},
		"usage":{"total_input_tokens":32,"total_output_tokens":0,"total_tokens":32,"input_tokens_by_modality":[{"modality":"text","tokens":20},{"modality":"image","tokens":12}]}
	}`
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.RequestURI() != "/v1beta/decisions" {
			t.Errorf("unexpected request %s %s", r.Method, r.URL.RequestURI())
		}
		if r.Header.Get("x-goog-api-key") != "test-key" || r.Header.Get("Content-Type") != "application/json" {
			t.Error("missing API key or JSON content type")
		}
		body, err := io.ReadAll(r.Body)
		if err != nil {
			t.Errorf("could not read request: %v", err)
		}
		checkJSON(t, body, wantRequest)
		io.WriteString(w, reply)
	}))
	defer srv.Close()

	model := gemini.DecideModel_gemini_decision_1
	client := gemini.New("test-key").SetBaseURL(srv.URL)
	req := decide.NewRequest(t.Context(), model,
		decide.Text("Return request"),
		decide.Image("image/png", []byte{1, 2}),
		decide.JSON(map[string]int{"order": 42}),
		decide.Text("See attachments."),
		decide.PDF([]byte{3, 4}),
		decide.MediaURI(decide.PartAudio, "audio/wav", "https://example.com/call.wav"),
		decide.Video("video/mp4", []byte{5, 6}),
	).Ask(
		decide.Predicate("damaged", "Is the item damaged?").WithCriteria("Broken item", "Undamaged item"),
		decide.Choice("queue", "Which queue?", decide.NewOption("billing", "Billing issues"), decide.NewOption("other", "")),
		decide.Score("severity", "How severe?", decide.NewLevel("low", ""), decide.NewLevel("high", "Fully blocked")),
	)
	res, err := client.Decide(req)
	if err != nil {
		t.Fatal(err)
	}
	wantAnswers := map[string]decide.Answer{
		"damaged":  {Name: "damaged", Type: decide.TypePredicate, Probability: 0.03, Confidence: 0.97},
		"queue":    {Name: "queue", Type: decide.TypeChoice, Choice: "other", Probabilities: map[string]float64{"other": 0.95, "billing": 0.05}, Confidence: 0.95},
		"severity": {Name: "severity", Type: decide.TypeScore, Score: 0, Probabilities: map[string]float64{"0": 1, "1": 0}, Legend: map[string]string{"0": "low", "1": "high: Fully blocked"}, Confidence: 1},
	}
	if !reflect.DeepEqual(res.Answers, wantAnswers) {
		t.Fatalf("unexpected answers: %+v", res.Answers)
	}
	meta := res.Metadata
	if meta.Model != gemini.Provider+"/gemini-decision-1" || meta.InputTokens != 32 || meta.TotalTokens != 32 || meta.OutputTokens != 0 {
		t.Errorf("unexpected metadata: %+v", meta)
	}
	data, err := json.Marshal(meta.Other["input_tokens_by_modality"])
	if err != nil {
		t.Fatal(err)
	}
	checkJSON(t, data, `[{"modality":"text","tokens":20},{"modality":"image","tokens":12}]`)
}

func TestDecideQuestionLimit(t *testing.T) {
	const limit = 1000
	answers := make(map[string]any, limit)
	req := decide.NewRequest(t.Context(), gemini.DecideModel_gemini_decision_1, decide.Text("blue"))
	for i := range limit {
		name := fmt.Sprintf("q%d", i)
		req.Ask(decide.Predicate(name, "Is it blue?"))
		answers[name] = map[string]any{"type": "noul", "noul": 0.99, "confidence": 0.99}
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Input     string
			Questions map[string]json.RawMessage
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.Input != "blue" || len(body.Questions) != limit {
			t.Errorf("expected text input and %d questions, got %q and %d questions (%v)", limit, body.Input, len(body.Questions), err)
		}
		json.NewEncoder(w).Encode(map[string]any{"answers": answers})
	}))
	defer srv.Close()
	client := gemini.New("test-key").SetBaseURL(srv.URL)
	if _, err := client.Decide(req); err != nil {
		t.Fatalf("%d questions: %v", limit, err)
	}
	req.Ask(decide.Predicate("last", "Is it blue?"))
	if _, err := client.Decide(req); err == nil {
		t.Error("expected error for 1001 questions")
	}
}

func TestDecideResponseErrors(t *testing.T) {
	for _, tc := range []struct {
		name   string
		status int
		body   string
	}{
		{"missing answer", 200, `{"answers":{}}`},
		{"unexpected answer", 200, `{"answers":{"q":{"type":"noul","noul":0.5,"confidence":0.5},"extra":{"type":"noul","noul":0.5,"confidence":0.5}}}`},
		{"wrong answer type", 200, `{"answers":{"q":{"type":"score","score":0,"confidence":1}}}`},
		{"missing probability", 200, `{"answers":{"q":{"type":"noul","confidence":0.8}}}`},
		{"malformed JSON", 200, `{"answers":`},
		{"provider error", 400, `{"error":{"code":"safety","message":"request blocked"}}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tc.status)
				io.WriteString(w, tc.body)
			}))
			defer srv.Close()
			req := decide.NewRequest(t.Context(), gemini.DecideModel_gemini_decision_1, decide.Text("blue")).
				Ask(decide.Predicate("q", "Is it blue?"))
			_, err := gemini.New("test-key").SetBaseURL(srv.URL).Decide(req)
			if err == nil {
				t.Fatal("expected an error")
			}
			if tc.status == 400 && (!strings.Contains(err.Error(), "400") || !strings.Contains(err.Error(), "request blocked")) {
				t.Errorf("response error lost status or message: %v", err)
			}
		})
	}
}
