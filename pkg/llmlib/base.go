package llmlib

import (
	"context"
	"fmt"
	"task-manager/pkg/envlib"

	"github.com/cloudwego/eino-ext/components/model/openai"
	"github.com/cloudwego/eino/components/model"
)

// NewChatModel initializes the LLM client based on environment variables
func NewChatModel(ctx context.Context) (model.ToolCallingChatModel, error) {
	// We use OpenAI as a default, but Eino supports Anthropic, DashScope, etc.
	// Ensure your envlib has these keys or hardcode for testing
	apiKey := envlib.LLMConfig.OpenAIKey

	config := &openai.ChatModelConfig{
		APIKey: apiKey,
		Model:  envlib.LLMConfig.OpenAIModel, // or "gpt-4-turbo"
	}

	m, err := openai.NewChatModel(ctx, config)
	if err != nil {
		return nil, fmt.Errorf("failed to init openai model: %w", err)
	}

	return m, nil
}
