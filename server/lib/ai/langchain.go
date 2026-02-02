package ai

import (
	"github.com/tmc/langchaingo/llms"
	"github.com/tmc/langchaingo/llms/openai"
)

func NewLangchain(apiKey string) (llms.Model, error) {

	llm, err := openai.New(
		openai.WithToken(apiKey),
		openai.WithModel("openai/gpt-oss-20b"),
		openai.WithBaseURL("https://api.groq.com/openai/v1"),
	)
	if err != nil {
		return nil, err
	}

	return llm, nil
}
