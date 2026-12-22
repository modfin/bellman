package vertexai_test

import (
	"os"
	"strings"
	"testing"

	"github.com/modfin/bellman/models/gen"
	"github.com/modfin/bellman/prompt"
	"github.com/modfin/bellman/services/vertexai"
	"github.com/modfin/bellman/testsuite"
	"github.com/modfin/bellman/tools"
)

func integrationClient(t *testing.T) *vertexai.Google {
	t.Helper()
	project := os.Getenv("VERTEXAI_PROJECT")
	region := os.Getenv("VERTEXAI_REGION")
	credentials := os.Getenv("VERTEXAI_CREDENTIALS")
	if project == "" || region == "" || credentials == "" {
		t.Skip("VERTEXAI_PROJECT/VERTEXAI_REGION/VERTEXAI_CREDENTIALS not set")
	}

	client, err := vertexai.New(vertexai.GoogleConfig{
		Project:    project,
		Region:     region,
		Credential: credentials,
	})
	if err != nil {
		t.Fatal(err)
	}
	return client
}

func TestVertexAIIntegration(t *testing.T) {
	client := integrationClient(t)

	var g *gen.Generator

	g = client.Generator(gen.WithModel(vertexai.GenModel_gemini_3_flash_preview))
	testsuite.Run(t, g, testsuite.Capabilities{
		Tools:               true,
		StructuredOutput:    true,
		Streaming:           true,
		Thinking:            true,
		Agent:               true,
		StreamThinkingTools: true,
		StreamAgentMultiHop: true,
	})
	g = client.Generator(gen.WithModel(vertexai.GenModel_gemini_3_5_flash_lite_latest))
	testsuite.Run(t, g, testsuite.Capabilities{
		Tools:               true,
		StructuredOutput:    true,
		Streaming:           true,
		Thinking:            false,
		Agent:               true,
		StreamThinkingTools: true,
		StreamAgentMultiHop: true,
	})

	testsuite.RunEmbed(t, client, vertexai.EmbedModel_text_004, testsuite.EmbedCapabilities{
		Single: true,
		Many:   true,
	})

	testsuite.RunDecide(t, client, vertexai.DecideModel_gemini_decision_2, testsuite.DecideCapabilities{
		Predicate: true,
		Choice:    true,
		Score:     true,
		JSONState: true,
		Images:    true,
	})
}

func streamTurn(t *testing.T, g *gen.Generator, history []prompt.Prompt) (blocks []prompt.Prompt, text string) {
	t.Helper()
	stream, err := g.WithContext(t.Context()).Stream(history...)
	if err != nil {
		t.Fatalf("Stream: %v", err)
	}
	var b strings.Builder
	for r := range stream {
		switch r.Type {
		case gen.TYPE_DELTA:
			if r.Role == prompt.AssistantRole {
				b.WriteString(r.Content)
			}
		case gen.TYPE_BLOCK:
			if r.Block != nil {
				blocks = append(blocks, *r.Block)
			}
		case gen.TYPE_ERROR:
			t.Fatalf("stream error: %s", r.Content)
		}
	}
	return blocks, b.String()
}

// TestVertexAIToolResponseRoles checks that models accept the roles bellman
// sends for tool responses, also when user text follows them.
func TestVertexAIToolResponseRoles(t *testing.T) {
	client := integrationClient(t)

	type args struct {
		Symbol string `json:"symbol" json-description:"the ticker symbol of a stock"`
	}
	priceTool := tools.NewTool("get_stock_price",
		tools.WithDescription("get the current price of a stock by its ticker symbol, one symbol per call"),
		tools.WithArgSchema(args{}),
	)

	for _, model := range []gen.Model{
		vertexai.GenModel_gemini_2_5_flash_latest,
		vertexai.GenModel_gemini_3_8_flash_latest,
		{Provider: vertexai.Provider, Name: "gemini-4-hydrogen"},
	} {
		for _, tc := range []struct {
			name  string
			after []prompt.Prompt
		}{
			{name: "tool_response_last"},
			{name: "user_text_after_tool_response", after: []prompt.Prompt{prompt.AsUser("This is your last turn: answer now.")}},
		} {
			t.Run(model.Name+"/"+tc.name, func(t *testing.T) {
				g := client.Generator(gen.WithModel(model)).
					System("You report stock prices. Look prices up with get_stock_price.").
					SetTools(priceTool)
				history := []prompt.Prompt{prompt.AsUser("What are the prices of VOLV-B.ST and ERIC-B.ST? Look up both at once.")}

				blocks, _ := streamTurn(t, g.SetToolConfig(tools.RequiredTool), history)
				history = append(history, blocks...)
				calls := 0
				for _, b := range blocks {
					if b.Role == prompt.ToolCallRole && b.ToolCall != nil {
						calls++
						history = append(history, prompt.AsToolResponse(b.ToolCall.ToolCallID, b.ToolCall.Name, `{"price":4711}`))
					}
				}
				if calls == 0 {
					t.Fatal("model made no tool call")
				}
				t.Logf("%d tool calls", calls)

				_, text := streamTurn(t, g.SetToolConfig(tools.NoTool), append(history, tc.after...))
				if !strings.Contains(strings.NewReplacer(",", "", " ", "", "\u00a0", "").Replace(text), "4711") {
					t.Fatalf("answer does not use the tool response: %q", text)
				}
			})
		}
	}
}
