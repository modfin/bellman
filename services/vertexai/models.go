package vertexai

import (
	"github.com/modfin/bellman/models/decide"
	"github.com/modfin/bellman/models/embed"
	"github.com/modfin/bellman/models/gen"
)

// thinkingLevelsWithMinimal is for the gemini 3+ models that, unlike the default, accept minimal.
var thinkingLevelsWithMinimal = []gen.ThinkingLevel{gen.ThinkingLevelMinimal, gen.ThinkingLevelLow, gen.ThinkingLevelMedium, gen.ThinkingLevelHigh}

// thinkingLevelsWithoutNone is for gemini 2.5 pro, which can't turn thinking off.
var thinkingLevelsWithoutNone = gen.ThinkingLevels[1:]

// https://cloud.google.com/vertex-ai/generative-ai/docs/learn/models#gemini-models

const Provider = "VertexAI"

var GenModel_gemini_4_argon_latest = gen.Model{
	Provider:       Provider,
	Name:           "gemini-4-argon",
	InputMaxToken:  1_048_576,
	OutputMaxToken: 65_536,
	ThinkingLevels: []gen.ThinkingLevel{gen.ThinkingLevelLow, gen.ThinkingLevelMedium, gen.ThinkingLevelHigh},
}
var GenModel_gemini_3_8_flash_latest = gen.Model{
	Provider:       Provider,
	Name:           "gemini-3.8-flash",
	InputMaxToken:  1_048_576,
	OutputMaxToken: 65_536,
}
var GenModel_gemini_3_7_flash_latest = gen.Model{
	Provider:       Provider,
	Name:           "gemini-3.7-flash",
	InputMaxToken:  1_048_576,
	OutputMaxToken: 65_536,
}
var GenModel_gemini_3_6_flash_latest = gen.Model{
	Provider:       Provider,
	Name:           "gemini-3.6-flash",
	InputMaxToken:  1_048_576,
	OutputMaxToken: 65_536,
	ThinkingLevels: thinkingLevelsWithMinimal,
}
var GenModel_gemini_3_5_flash_latest = gen.Model{
	Provider:       Provider,
	Name:           "gemini-3.5-flash",
	InputMaxToken:  1_048_576,
	OutputMaxToken: 65_536,
	ThinkingLevels: thinkingLevelsWithMinimal,
}
var GenModel_gemini_3_5_flash_lite_latest = gen.Model{
	Provider:       Provider,
	Name:           "gemini-3.5-flash-lite",
	InputMaxToken:  1_048_576,
	OutputMaxToken: 65_536,
	ThinkingLevels: thinkingLevelsWithMinimal,
}
var GenModel_gemini_3_1_flash_lite_latest = gen.Model{
	Provider:       Provider,
	Name:           "gemini-3.1-flash-lite",
	InputMaxToken:  1_048_576,
	OutputMaxToken: 65_536,
	ThinkingLevels: thinkingLevelsWithMinimal,
}
var GenModel_gemini_2_5_pro_latest = gen.Model{
	Provider:           Provider,
	Name:               "gemini-2.5-pro",
	InputMaxToken:      1_048_576,
	OutputMaxToken:     65_536,
	ThinkingLevels:     thinkingLevelsWithoutNone,
	UsesThinkingBudget: true,
}
var GenModel_gemini_2_5_flash_latest = gen.Model{
	Provider:           Provider,
	Name:               "gemini-2.5-flash",
	InputMaxToken:      1_048_576,
	OutputMaxToken:     65_536,
	UsesThinkingBudget: true,
}

var GenModel_gemini_2_5_flash_lite_latest = gen.Model{
	Provider:           Provider,
	Name:               "gemini-2.5-flash-lite",
	InputMaxToken:      1_048_576,
	OutputMaxToken:     65_536,
	UsesThinkingBudget: true,
}

// Deprecated: gemini-3-pro-preview has been shut down; use GenModel_gemini_3_1_pro_preview.
var GenModel_gemini_3_pro_preview = gen.Model{
	Provider:       Provider,
	Name:           "gemini-3-pro-preview",
	InputMaxToken:  1_048_576,
	OutputMaxToken: 65_536,
	ThinkingLevels: []gen.ThinkingLevel{gen.ThinkingLevelLow, gen.ThinkingLevelHigh},
}
var GenModel_gemini_3_1_pro_preview = gen.Model{
	Provider:       Provider,
	Name:           "gemini-3.1-pro-preview",
	InputMaxToken:  1_048_576,
	OutputMaxToken: 65_536,
	ThinkingLevels: []gen.ThinkingLevel{gen.ThinkingLevelLow, gen.ThinkingLevelMedium, gen.ThinkingLevelHigh},
}
var GenModel_gemini_3_flash_preview = gen.Model{
	Provider:       Provider,
	Name:           "gemini-3-flash-preview",
	InputMaxToken:  1_048_576,
	OutputMaxToken: 65_536,
	ThinkingLevels: thinkingLevelsWithMinimal,
}

var GenModel_gemini_3_1_flash_lite_preview = gen.Model{
	Provider:       Provider,
	Name:           "gemini-3.1-flash-lite-preview",
	InputMaxToken:  1_048_576,
	OutputMaxToken: 65_536,
	ThinkingLevels: thinkingLevelsWithMinimal,
}

// https://cloud.google.com/vertex-ai/generative-ai/docs/embeddings/get-text-embeddings#supported-models

var EmbedModel_gemini_001 = embed.Model{
	Provider:         Provider,
	Name:             "gemini-embedding-001",
	Description:      "State-of-the-art performance across English, multilingual and code tasks. It unifies the previously specialized models like text-embedding-005 and text-multilingual-embedding-002 and achieves better performance in their respective domains.",
	InputMaxTokens:   2048,
	OutputDimensions: 3072,
}
var EmbedModel_text_005 = embed.Model{
	Provider:         Provider,
	Name:             "text-embedding-005",
	Description:      "see https://cloud.google.com/vertex-ai/generative-ai/docs/model-reference/text-embeddings-api",
	InputMaxTokens:   2048,
	OutputDimensions: 768,
}
var EmbedModel_text_004 = embed.Model{
	Provider:         Provider,
	Name:             "text-embedding-004",
	Description:      "see https://cloud.google.com/vertex-ai/generative-ai/docs/model-reference/text-embeddings-api",
	InputMaxTokens:   2048,
	OutputDimensions: 768,
}
var EmbedMode_multilang_002 = embed.Model{
	Provider:         Provider,
	Name:             "text-multilingual-embedding-002",
	Description:      "see https://cloud.google.com/vertex-ai/generative-ai/docs/model-reference/text-embeddings-api",
	InputMaxTokens:   2048,
	OutputDimensions: 768,
}

// var EmbedModel_text_gecko_001 = embed.Model{  // deprecated?
//
//		Provider:         Provider,
//		Name:             "textembedding-gecko@001",
//		Description:      "see https://cloud.google.com/vertex-ai/generative-ai/docs/model-reference/text-embeddings-api",
//		InputMaxTokens:   2048,
//		OutputDimensions: 768,
//	}
var EmbedModel_text_gecko_003 = embed.Model{
	Provider:         Provider,
	Name:             "textembedding-gecko@003",
	Description:      "see https://cloud.google.com/vertex-ai/generative-ai/docs/model-reference/text-embeddings-api",
	InputMaxTokens:   2048,
	OutputDimensions: 768,
}

var EmbedModel_text_gecko_multilang_001 = embed.Model{
	Provider:         Provider,
	Name:             "textembedding-gecko-multilingual@001",
	Description:      "see https://cloud.google.com/vertex-ai/generative-ai/docs/model-reference/text-embeddings-api",
	InputMaxTokens:   2048,
	OutputDimensions: 768,
}

// https://docs.cloud.google.com/gemini/platform/models/capabilities/decisions

var DecideModel_gemini_decision_2 = decide.Model{
	Provider:      Provider,
	Name:          "gemini-decision-2",
	SupportImages: true,
	Description:   "The only model served by Vertex AI's Decisions API. Billed on input tokens only; served from global, eu and us.",
}

const EmbedDimensions = 768

const TypeDocument embed.Type = "RETRIEVAL_DOCUMENT"
const TypeQuery embed.Type = "RETRIEVAL_QUERY"
const TypeQuestionAnswer embed.Type = "QUESTION_ANSWERING"
const TypeFactVerification embed.Type = "FACT_VERIFICATION"
const TypeCodeRetrieval embed.Type = "CODE_RETRIEVAL_QUERY"
const TypeClustering embed.Type = "CLUSTERING"
const TypeClassification embed.Type = "CLASSIFICATION"
const TypeSemanticSimilarity embed.Type = "SEMANTIC_SIMILARITY"

var EmbedModels = map[string]embed.Model{
	EmbedModel_text_005.Name:     EmbedModel_text_005,
	EmbedModel_text_004.Name:     EmbedModel_text_004,
	EmbedMode_multilang_002.Name: EmbedMode_multilang_002,
	EmbedModel_gemini_001.Name:   EmbedModel_gemini_001,
}

var GenModels = map[string]gen.Model{
	GenModel_gemini_2_5_pro_latest.Name:        GenModel_gemini_2_5_pro_latest,
	GenModel_gemini_2_5_flash_latest.Name:      GenModel_gemini_2_5_flash_latest,
	GenModel_gemini_2_5_flash_lite_latest.Name: GenModel_gemini_2_5_flash_lite_latest,
	GenModel_gemini_3_1_pro_preview.Name:       GenModel_gemini_3_1_pro_preview,
	GenModel_gemini_3_flash_preview.Name:       GenModel_gemini_3_flash_preview,
	GenModel_gemini_3_1_flash_lite_latest.Name: GenModel_gemini_3_1_flash_lite_latest,
	GenModel_gemini_3_5_flash_latest.Name:      GenModel_gemini_3_5_flash_latest,
	GenModel_gemini_3_5_flash_lite_latest.Name: GenModel_gemini_3_5_flash_lite_latest,
	GenModel_gemini_3_6_flash_latest.Name:      GenModel_gemini_3_6_flash_latest,
	GenModel_gemini_3_7_flash_latest.Name:      GenModel_gemini_3_7_flash_latest,
	GenModel_gemini_3_8_flash_latest.Name:      GenModel_gemini_3_8_flash_latest,
	GenModel_gemini_4_argon_latest.Name:        GenModel_gemini_4_argon_latest,
}
