package gemini

import (
	"fmt"

	"github.com/modfin/bellman/models"
	"github.com/modfin/bellman/models/decide"
)

type answer struct {
	Type          string             `json:"type"`
	Noul          *float64           `json:"noul"`
	Choice        string             `json:"choice"`
	Score         *float64           `json:"score"`
	Probabilities map[string]float64 `json:"probabilities"`
	Legend        map[string]string  `json:"legend"`
	Confidence    float64            `json:"confidence"`
}

type decisionResponse struct {
	Answers map[string]answer `json:"answers"`
	Usage   struct {
		InputTokens   int              `json:"total_input_tokens"`
		OutputTokens  int              `json:"total_output_tokens"`
		TotalTokens   int              `json:"total_tokens"`
		InputModality []map[string]any `json:"input_tokens_by_modality"`
	} `json:"usage"`
}

func (r decisionResponse) response(request *decide.Request) (*decide.Response, error) {
	answers := make(map[string]decide.Answer, len(request.Questions))
	for _, q := range request.Questions {
		raw, ok := r.Answers[q.Name]
		if !ok {
			return nil, fmt.Errorf("no answer for question %q in Gemini response", q.Name)
		}
		if raw.Type != questionType(q.Type) {
			return nil, fmt.Errorf("answer for %s question %q has type %q", q.Type, q.Name, raw.Type)
		}
		a := decide.Answer{Name: q.Name, Type: q.Type, Confidence: raw.Confidence}
		switch {
		case q.Type == decide.TypePredicate && raw.Noul != nil:
			a.Probability = *raw.Noul
		case q.Type == decide.TypeChoice && raw.Choice != "" && len(raw.Probabilities) > 0:
			a.Choice = raw.Choice
			a.Probabilities = raw.Probabilities
		case q.Type == decide.TypeScore && raw.Score != nil && len(raw.Probabilities) > 0:
			a.Score = *raw.Score
			a.Probabilities = raw.Probabilities
			a.Legend = raw.Legend
		default:
			return nil, fmt.Errorf("incomplete %s answer for question %q in Gemini response", q.Type, q.Name)
		}
		answers[q.Name] = a
	}
	if len(answers) != len(r.Answers) {
		return nil, fmt.Errorf("Gemini returned answers for unrequested questions")
	}
	metadata := models.Metadata{
		Model:        request.Model.FQN(),
		InputTokens:  r.Usage.InputTokens,
		OutputTokens: r.Usage.OutputTokens,
		TotalTokens:  r.Usage.TotalTokens,
	}
	if r.Usage.InputModality != nil {
		metadata.Other = map[string]any{"input_tokens_by_modality": r.Usage.InputModality}
	}
	return &decide.Response{Answers: answers, Metadata: metadata}, nil
}
