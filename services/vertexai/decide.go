package vertexai

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"
	"sync/atomic"

	"github.com/modfin/bellman/models"
	"github.com/modfin/bellman/models/decide"
)

// https://docs.cloud.google.com/gemini/platform/models/capabilities/decisions
//
// POST /v1beta1/projects/{project}/locations/{location}/decisions with a
// shared input and a map of typed questions. The API is only served from the
// global, eu and us locations.

type decisionBlock struct {
	Type     string `json:"type"` // "text" | "image"
	Text     string `json:"text,omitempty"`
	MimeType string `json:"mime_type,omitempty"`
	Data     string `json:"data,omitempty"`
}

type decisionQuestion struct {
	Type         string `json:"type"` // "noul" | "choice" | "score"
	Instructions string `json:"instructions"`
	// Criteria is a map of option id to description for a choice and an
	// ordered list of level descriptions for a score.
	Criteria any `json:"criteria,omitempty"`
}

type decisionRequest struct {
	Model     string                      `json:"model"`
	Input     any                         `json:"input"` // string or []decisionBlock
	Questions map[string]decisionQuestion `json:"questions"`
}

type decisionAnswer struct {
	Type          string             `json:"type"`
	Noul          *float64           `json:"noul,omitempty"`
	Choice        string             `json:"choice,omitempty"`
	Score         *float64           `json:"score,omitempty"`
	Probabilities map[string]float64 `json:"probabilities,omitempty"`
	Confidence    *float64           `json:"confidence,omitempty"`
}

type decisionResponse struct {
	Answers map[string]decisionAnswer `json:"answers"`
	Usage   *struct {
		TotalInputTokens  int `json:"total_input_tokens"`
		TotalOutputTokens int `json:"total_output_tokens"`
		TotalTokens       int `json:"total_tokens"`
	} `json:"usage,omitempty"`
	PromptFeedback *struct {
		BlockReason        string `json:"block_reason"`
		BlockReasonMessage string `json:"block_reason_message"`
	} `json:"prompt_feedback,omitempty"`
}

var decisionKeyPattern = regexp.MustCompile(`^[A-Za-z0-9_-]{1,64}$`)

const decisionMaxOptionLen = 128

// decisionLocation maps a region to the location serving decisions. The
// multi-regions are used as is and a single region falls back to the
// multi-region containing it.
func decisionLocation(region string) (string, error) {
	switch {
	case region == "global", region == "eu", region == "us":
		return region, nil
	case strings.HasPrefix(region, "europe-"):
		return "eu", nil
	case strings.HasPrefix(region, "us-"):
		return "us", nil
	}
	return "", fmt.Errorf("decisions are only served from global, eu and us, not %q; set the region in the model config", region)
}

func (g *Google) decisionURL(model decide.Model) (string, error) {
	region := g.config.Region
	project := g.config.Project
	if r, ok := model.Config["region"].(string); ok {
		region = r
	}
	if p, ok := model.Config["project"].(string); ok {
		project = p
	}

	if !regionPattern.MatchString(region) {
		return "", fmt.Errorf("region %q contains invalid characters, only global, eu, us or [a-z]+-[a-z]+[1-9][0-9]* is allowed", region)
	}
	if !projectIdPattern.MatchString(project) {
		return "", fmt.Errorf("project %q contains invalid characters, only [a-z]([a-z0-9-]{4,28}[a-z0-9])? is allowed", project)
	}
	location, err := decisionLocation(region)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("https://%s/v1beta1/projects/%s/locations/%s/decisions", apiHost(location), project, location), nil
}

func toDecisionRequest(request *decide.Request) (decisionRequest, error) {
	reqModel := decisionRequest{
		Model:     request.Model.Name,
		Input:     request.StateText(),
		Questions: make(map[string]decisionQuestion, len(request.Questions)),
	}
	if request.HasImages() {
		var blocks []decisionBlock
		for _, p := range request.State {
			switch p.Type {
			case decide.PartImage:
				mime := p.Mime
				if mime == "" {
					mime = "image/jpeg"
				}
				blocks = append(blocks, decisionBlock{Type: "image", MimeType: mime, Data: p.Data})
			default:
				blocks = append(blocks, decisionBlock{Type: "text", Text: p.AsText()})
			}
		}
		reqModel.Input = blocks
	}

	for _, q := range request.Questions {
		if !decisionKeyPattern.MatchString(q.Name) {
			return reqModel, fmt.Errorf("question name %q is not allowed, only [A-Za-z0-9_-]{1,64} is", q.Name)
		}
		dq := decisionQuestion{Type: string(q.Type), Instructions: q.Instructions}
		switch q.Type {
		case decide.TypePredicate:
			dq.Type = "noul"
			dq.Instructions = predicateInstructions(q)
		case decide.TypeChoice:
			criteria := make(map[string]string, len(q.Options))
			for _, o := range q.Options {
				if len(o.Value) > decisionMaxOptionLen {
					return reqModel, fmt.Errorf("question %q: option %q is longer than %d characters", q.Name, o.Value, decisionMaxOptionLen)
				}
				criteria[o.Value] = o.Description
			}
			dq.Criteria = criteria
		case decide.TypeScore:
			criteria := make([]string, len(q.Levels))
			for i, l := range q.Levels {
				criteria[i] = l.Text()
			}
			dq.Criteria = criteria
		}
		reqModel.Questions[q.Name] = dq
	}
	return reqModel, nil
}

func predicateInstructions(q decide.Question) string {
	var b strings.Builder
	b.WriteString(q.Instructions)
	if q.True != "" {
		b.WriteString("\nTrue when: ")
		b.WriteString(q.True)
	}
	if q.False != "" {
		b.WriteString("\nFalse when: ")
		b.WriteString(q.False)
	}
	return b.String()
}

func fromDecisionResponse(request *decide.Request, respModel decisionResponse) (*decide.Response, error) {
	response := &decide.Response{
		Answers: make(map[string]decide.Answer, len(request.Questions)),
		Metadata: models.Metadata{
			Model: request.Model.FQN(),
		},
	}
	if respModel.Usage != nil {
		response.Metadata.InputTokens = respModel.Usage.TotalInputTokens
		response.Metadata.OutputTokens = respModel.Usage.TotalOutputTokens
		response.Metadata.TotalTokens = respModel.Usage.TotalTokens
		if response.Metadata.TotalTokens == 0 {
			response.Metadata.TotalTokens = respModel.Usage.TotalInputTokens + respModel.Usage.TotalOutputTokens
		}
	}

	// A blocked request succeeds without answers, so every question is refused.
	blocked := respModel.PromptFeedback != nil && respModel.PromptFeedback.BlockReason != ""
	if blocked {
		response.Metadata.Other = map[string]any{
			"block_reason":         respModel.PromptFeedback.BlockReason,
			"block_reason_message": respModel.PromptFeedback.BlockReasonMessage,
		}
	}

	for _, q := range request.Questions {
		da, ok := respModel.Answers[q.Name]
		if !ok {
			if blocked {
				response.Answers[q.Name] = decide.Answer{Name: q.Name, Type: q.Type, Refused: true}
				continue
			}
			return nil, fmt.Errorf("no answer for question %q in vertexai response", q.Name)
		}
		a := decide.Answer{Name: q.Name, Type: q.Type, Probabilities: da.Probabilities}
		if da.Confidence != nil {
			a.Confidence = *da.Confidence
		}
		switch {
		case q.Type == decide.TypePredicate && da.Type == "noul":
			if da.Noul != nil {
				a.Probability = *da.Noul
			}
			a.Probabilities = nil
			a.Confidence = 0
		case q.Type == decide.TypeChoice && da.Type == "choice":
			a.Choice = da.Choice
		case q.Type == decide.TypeScore && da.Type == "score":
			if da.Score != nil {
				a.Score = *da.Score
			}
		default:
			return nil, fmt.Errorf("answer for %s question %q has type %q", q.Type, q.Name, da.Type)
		}
		response.Answers[q.Name] = a
	}
	return response, nil
}

func (g *Google) Decide(request *decide.Request) (*decide.Response, error) {
	var reqc = atomic.AddInt64(&requestNo, 1)

	if err := request.Validate(); err != nil {
		return nil, fmt.Errorf("invalid decide request, %w", err)
	}
	if !modelNamePattern.MatchString(request.Model.Name) {
		return nil, fmt.Errorf("model name %q contains invalid characters, only [\\w.-]+ is allowed", request.Model.Name)
	}

	u, err := g.decisionURL(request.Model)
	if err != nil {
		return nil, err
	}
	reqModel, err := toDecisionRequest(request)
	if err != nil {
		return nil, err
	}
	body, err := json.Marshal(reqModel)
	if err != nil {
		return nil, fmt.Errorf("could not marshal google request, %w", err)
	}

	hreq, err := http.NewRequestWithContext(request.Context(), "POST", u, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("could not create google request, %w", err)
	}
	hreq.Header.Set("Content-Type", "application/json")

	g.log("[decide] request",
		"request", reqc,
		"model", request.Model.FQN(),
		"questions", len(request.Questions),
		"images", request.HasImages(),
	)

	resp, err := g.client.Do(hreq)
	if err != nil {
		return nil, fmt.Errorf("could not post google request, %w", err)
	}
	defer resp.Body.Close()

	body, err = io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("could not read google response, %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status code, %d, %s", resp.StatusCode, string(body))
	}

	var respModel decisionResponse
	if err := json.Unmarshal(body, &respModel); err != nil {
		return nil, fmt.Errorf("could not decode google response, %w", err)
	}
	response, err := fromDecisionResponse(request, respModel)
	if err != nil {
		return nil, err
	}

	g.log("[decide] response",
		"request", reqc,
		"model", request.Model.FQN(),
		"answers", len(response.Answers),
		"token-input", response.Metadata.InputTokens,
		"token-total", response.Metadata.TotalTokens,
	)
	return response, nil
}
