package agents

// import (
// 	"context"
// 	"encoding/json"
// 	"task-manager/pkg/llmlib"
// 	"task-manager/pkg/llmlib/prompts"

// 	"github.com/cloudwego/eino/adk"
// 	"github.com/cloudwego/eino/components/model"
// 	"github.com/cloudwego/eino/components/tool"
// 	"github.com/cloudwego/eino/compose"
// )

// // NewPRReviewerAgent creates a ChatModelAgent that uses deterministic graphs as tools.
// // This is the most "seamless" way to bridge your Go logic with LLM reasoning.
// func NewPRReviewerAgent(ctx context.Context, cm model.ToolCallingChatModel, tools []tool.BaseTool) (*adk.Runner, error) {

// 	// 1. Configure the Agent
// 	agent, err := adk.NewChatModelAgent(ctx, &adk.ChatModelAgentConfig{
// 		Model: cm,
// 		// This provides the agent with the ability to fetch diffs and task context
// 		ToolsConfig: adk.ToolsConfig{
// 			ToolsNodeConfig: compose.ToolsNodeConfig{
// 				Tools: tools,
// 			},
// 		},
// 		// Enforce JSON output for your DB
// 		Instruction: prompts.PRReviewSystemPrompt,
// 	})
// 	if err != nil {
// 		return nil, err
// 	}

// 	// 2. Wrap in a Runner for easy execution in your Worker
// 	return adk.NewRunner(ctx, adk.RunnerConfig{
// 		Agent: agent,
// 	}), nil
// }

// // InvokeReview is the entry point for your worker
// func InvokeReview(ctx context.Context, runner *adk.Runner, input string) (*llmlib.AIReviewResponse, error) {
// 	// The runner handles the ReAct loop (model -> tool -> model)
// 	iter := runner.Query(ctx, input)

// 	var finalContent string
// 	for {
// 		event, ok := iter.Next()
// 		if !ok {
// 			break
// 		}
// 		if event.Output.MessageOutput.Message != nil {
// 			finalContent += event.Output.MessageOutput.Message.Content
// 		}
// 	}

// 	var resp llmlib.AIReviewResponse
// 	if err := json.Unmarshal([]byte(finalContent), &resp); err != nil {
// 		return nil, err
// 	}

// 	return &resp, nil
// }
