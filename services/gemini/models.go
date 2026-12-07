package gemini

import "github.com/modfin/bellman/models/decide"

const Provider = "Gemini"

// https://aistudio.google.com/docs/models/gemini-decision-1
var DecideModel_gemini_decision_1 = decide.Model{
	Provider:         Provider,
	Name:             "gemini-decision-1",
	InputMaxTokens:   262_144,
	SupportImages:    true,
	SupportAudio:     true,
	SupportVideo:     true,
	SupportDocuments: true,
}
