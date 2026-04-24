package main

// import (
// 	"context"
// 	"fmt"
// 	"task-manager/pkg/envlib"

// 	"github.com/cloudwego/eino-ext/components/model/openai"
// 	"github.com/cloudwego/eino/components/model"
// )

// func main() {
// 	// Initialize environment first
// 	envlib.Init()

// 	ctx := context.Background()

// 	if envlib.LLMConfig.OpenAIKey == "" {
// 		fmt.Println("Error: OPENAI_API_KEY not found in environment")
// 		return
// 	}

// 	modelName := envlib.LLMConfig.OpenAIModel
// 	if modelName == "" {
// 		modelName = "gpt-4o"
// 	}

// 	// Initialize OpenAI Model using envlib
// 	chatModel, err := openai.NewChatModel(ctx, &openai.ChatModelConfig{
// 		Model:  modelName,
// 		APIKey: envlib.LLMConfig.OpenAIKey,
// 	})
// 	if err != nil {
// 		fmt.Printf("Error creating model: %v\n", err)
// 		return
// 	}

// 	// Simple Query
// 	res, err := chatModel.Generate(ctx, []model.Message{
// 		{Role: model.User, Content: "Confirm Eino is working with envlib!"},
// 	})
// 	if err != nil {
// 		fmt.Printf("Error generating: %v\n", err)
// 		return
// 	}

// 	fmt.Println("Response:", res.Content)
// }
