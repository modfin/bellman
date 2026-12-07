package gemini

import (
	"fmt"
	"regexp"

	"github.com/modfin/bellman/models/decide"
)

// https://aistudio.google.com/docs/decisions-api#request
type decisionRequest struct {
	Model     string              `json:"model"`
	Input     any                 `json:"input"` // string or []contentBlock
	Questions map[string]question `json:"questions"`
}

type contentBlock struct {
	Type string `json:"type"`
	Text string `json:"text,omitempty"`
	Mime string `json:"mime_type,omitempty"`
	Data string `json:"data,omitempty"`
	URI  string `json:"uri,omitempty"`
}

type question struct {
	Type         string `json:"type"`
	Instructions string `json:"instructions"`
	Criteria     any    `json:"criteria,omitempty"`
}

type predicateCriteria struct {
	True  string `json:"true_description,omitempty"`
	False string `json:"false_description,omitempty"`
}

var questionName = regexp.MustCompile(`^[A-Za-z0-9_-]{1,64}$`)

func questionType(t decide.QuestionType) string {
	if t == decide.TypePredicate {
		return "noul"
	}
	return string(t)
}

func newDecisionRequest(r *decide.Request) (*decisionRequest, error) {
	if err := r.Validate(); err != nil {
		return nil, err
	}
	if len(r.Questions) > 1000 {
		return nil, fmt.Errorf("at most 1000 questions are allowed, got %d", len(r.Questions))
	}
	questions := make(map[string]question, len(r.Questions))
	for _, q := range r.Questions {
		if !questionName.MatchString(q.Name) {
			return nil, fmt.Errorf("question name %q must match %s", q.Name, questionName)
		}
		wire := question{Type: questionType(q.Type), Instructions: q.Instructions}
		switch q.Type {
		case decide.TypePredicate:
			if q.True != "" || q.False != "" {
				wire.Criteria = predicateCriteria{True: q.True, False: q.False}
			}
		case decide.TypeChoice:
			options := make(map[string]string, len(q.Options))
			for _, o := range q.Options {
				options[o.Value] = o.Description
			}
			wire.Criteria = options
		case decide.TypeScore:
			levels := make([]string, len(q.Levels))
			for i, level := range q.Levels {
				levels[i] = level.Text()
			}
			wire.Criteria = levels
		}
		questions[q.Name] = wire
	}
	return &decisionRequest{Model: r.Model.Name, Input: decisionInput(r.State), Questions: questions}, nil
}

func decisionInput(state []decide.Part) any {
	if len(state) == 1 && (state[0].Type == decide.PartText || state[0].Type == decide.PartJSON) {
		return state[0].AsText()
	}
	blocks := make([]contentBlock, len(state))
	for i, p := range state {
		switch p.Type {
		case decide.PartText, decide.PartJSON:
			text := p.AsText()
			// Gemini concatenates adjacent text blocks without a separator.
			if i > 0 && blocks[i-1].Type == "text" {
				text = "\n\n" + text
			}
			blocks[i] = contentBlock{Type: "text", Text: text}
		default:
			mime := p.Mime
			if p.Type == decide.PartImage && mime == "" {
				mime = "image/jpeg"
			}
			blocks[i] = contentBlock{Type: string(p.Type), Mime: mime, Data: p.Data, URI: p.URI}
		}
	}
	return blocks
}
