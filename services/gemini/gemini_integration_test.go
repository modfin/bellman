package gemini_test

import (
	"os"
	"testing"

	"github.com/modfin/bellman/services/gemini"
	"github.com/modfin/bellman/testsuite"
)

func TestGeminiIntegration(t *testing.T) {
	key := os.Getenv("GEMINI_API_KEY")
	if key == "" {
		t.Skip("GEMINI_API_KEY not set")
	}
	testsuite.RunDecide(t, gemini.New(key), gemini.DecideModel_gemini_decision_1, testsuite.DecideCapabilities{
		Predicate: true,
		Choice:    true,
		Score:     true,
		Images:    true,
	})
}
