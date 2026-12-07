// Package gemini provides a decision client for the Gemini Developer API.
package gemini

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"

	"github.com/modfin/bellman/models/decide"
)

const defaultBaseURL = "https://generativelanguage.googleapis.com"

type Gemini struct {
	apiKey  string
	baseURL string
	Log     *slog.Logger `json:"-"`
}

func New(apiKey string) *Gemini {
	return &Gemini{apiKey: apiKey, baseURL: defaultBaseURL}
}

func (g *Gemini) Provider() string {
	return Provider
}

func (g *Gemini) SetBaseURL(baseURL string) *Gemini {
	g.baseURL = baseURL
	return g
}

func (g *Gemini) SetLogger(logger *slog.Logger) *Gemini {
	g.Log = logger
	return g
}

func (g *Gemini) Decide(request *decide.Request) (*decide.Response, error) {
	payload, err := newDecisionRequest(request)
	if err != nil {
		return nil, fmt.Errorf("invalid Gemini decision request: %w", err)
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("encode Gemini decision request: %w", err)
	}
	endpoint, err := url.JoinPath(g.baseURL, "v1beta/decisions")
	if err != nil {
		return nil, fmt.Errorf("construct Gemini decisions URL: %w", err)
	}
	req, err := http.NewRequestWithContext(request.Context(), http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("create Gemini decision request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-goog-api-key", g.apiKey)
	if g.Log != nil {
		g.Log.Debug("[bellman/gemini] [decide] request", "model", request.Model.FQN(), "questions", len(request.Questions))
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("post Gemini decision request: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		message, err := io.ReadAll(resp.Body)
		if err != nil {
			return nil, fmt.Errorf("read Gemini decision error (HTTP %d): %w", resp.StatusCode, err)
		}
		return nil, fmt.Errorf("Gemini decisions returned HTTP %d: %s", resp.StatusCode, message)
	}
	var result decisionResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("decode Gemini decision response: %w", err)
	}
	return result.response(request)
}
