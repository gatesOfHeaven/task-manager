# llmlib

Package `llmlib` provides the LLM integration layer for AI-powered PR review. It exposes a
`ReviewExecutor` interface, concrete (mock) and future real implementations, shared data schemas,
system prompt constants, and a factory for initializing a chat model backed by OpenAI via the
[Eino](https://github.com/cloudwego/eino) framework.

---

## Package layout

```
pkg/llmlib/
├── base.go              – chat-model factory (NewChatModel)
├── executor.go          – ReviewExecutor interface + MockReviewExecutor
├── schemas.go           – shared input/output types
├── prompts/
│   └── pr_reviewer.go   – system-prompt constant (TaskAgentInstruction)
├── agents/
│   └── pr_reviewer.go   – ReAct-loop agent (currently inactive / commented out)
└── tools/
    └── get_diff.go      – placeholder for a diff-fetching tool (empty)
```

---

## Core concepts

### Data flow

```
PRReviewInput  ──►  ReviewExecutor.Execute()  ──►  AIReviewResponse
     │                                                    │
     │  { PRTitle, PRDescription, Diff,                   │  { Summary, State, []AIComment }
     │    TaskDescription }                               │
```

`PRReviewInput` is assembled by the caller (typically `ai_review_worker`) from GitLab merge-request
context. `AIReviewResponse` maps directly onto the `pr_reviews` / `pr_comments` database tables.

### ReviewExecutor

`ReviewExecutor` is the single interface that callers depend on. Swap implementations without
touching any downstream code.

```go
type ReviewExecutor interface {
    Execute(ctx context.Context, input PRReviewInput) (AIReviewResponse, error)
}
```

| Implementation | Source | Purpose |
|---|---|---|
| `MockReviewExecutor` | `executor.go` | Returns static data; safe for tests & local dev |
| *(real executor)* | pending | Will wire `NewChatModel` + Eino agent graph |

---

## API reference

### `base.go`

```go
func NewChatModel(ctx context.Context) (model.ToolCallingChatModel, error)
```

Initialises an OpenAI-backed `ToolCallingChatModel` using the Eino `openai` component.
Reads credentials from `envlib.LLMConfig`:

| Env field | Description |
|---|---|
| `LLMConfig.OpenAIKey` | OpenAI API key |
| `LLMConfig.OpenAIModel` | Model identifier (e.g. `gpt-4o`) |

Returns a wrapped error `"failed to init openai model: ..."` on failure.

---

### `executor.go`

```go
type ReviewExecutor interface {
    Execute(ctx context.Context, input PRReviewInput) (AIReviewResponse, error)
}

func NewMockReviewExecutor() ReviewExecutor
```

`NewMockReviewExecutor` returns a `MockReviewExecutor` that always succeeds with a single
hard-coded comment on `main.go:1` and state `"commented"`. Use it in tests or to bring up the
worker without a live LLM key.

---

### `schemas.go`

```go
// Input sent to the executor.
type PRReviewInput struct {
    PRTitle         string
    PRDescription   string
    Diff            string
    TaskDescription string
}

// Top-level review result. State is one of: "approved", "changes_requested", "commented".
type AIReviewResponse struct {
    Summary  string      `json:"summary"`
    State    string      `json:"state"`
    Comments []AIComment `json:"comments"`
}

// A single inline comment; maps to the pr_comments table.
type AIComment struct {
    FilePath string `json:"file_path"`
    Line     int    `json:"line"`
    Comment  string `json:"comment"`
}
```

---

### `prompts/pr_reviewer.go`

```go
const TaskAgentInstruction string
```

Go `text/template`-style system prompt for the task-management agent. Template variables:

| Variable | Description |
|---|---|
| `{{.CurrentTime}}` | Current UTC timestamp injected at runtime |
| `{{.UserID}}` | ID of the authenticated user |

Render with `text/template` before passing to the model.

---

## Configuration

All LLM config is read through `pkg/envlib`. The relevant struct fields are:

```go
envlib.LLMConfig.OpenAIKey   // OPENAI_KEY  (required for real executor)
envlib.LLMConfig.OpenAIModel // OPENAI_MODEL (e.g. "gpt-4o")
```

No LLM config is needed when using `MockReviewExecutor`.

---

## Usage example

```go
// Using the mock executor (tests / local dev)
executor := llmlib.NewMockReviewExecutor()

input := llmlib.PRReviewInput{
    PRTitle:         "Add user authentication",
    PRDescription:   "Implements JWT-based auth",
    Diff:            diffString,
    TaskDescription: "Task #42 – auth epic",
}

response, err := executor.Execute(ctx, input)
if err != nil {
    return err
}

fmt.Println(response.State)    // "commented"
fmt.Println(response.Summary)  // "Mock review generated successfully."

// Switching to a real executor (once implemented):
//
//   chatModel, err := llmlib.NewChatModel(ctx)
//   executor := llmlib.NewRealReviewExecutor(chatModel)
```

---

## Integration with ai_review_worker

`pkg/workerlib/ai_review_worker` is the only current consumer of this package:

- `trigger.go` – instantiates `MockReviewExecutor` via `llmlib.NewMockReviewExecutor()` and passes
  it into the worker handler.  
  > **TODO**: replace with the real executor once it is implemented.
- `pipeline.go` – calls `executor.Execute(ctx, input)` and maps `AIReviewResponse.Comments` to the
  internal `Comment` type before persisting to the database.

---

## Extending the package

### Implementing a real executor

1. Create a new file (e.g. `executor_real.go`) and implement `ReviewExecutor`.
2. Call `NewChatModel` to obtain a `ToolCallingChatModel`.
3. Use `prompts.TaskAgentInstruction` (rendered with `text/template`) as the system message.
4. Replace `NewMockReviewExecutor()` in `ai_review_worker/trigger.go` with your constructor.

### Activating the ReAct-loop agent

`agents/pr_reviewer.go` contains a commented-out graph-based agent using Eino ADK. To activate:
1. Implement `tools/get_diff.go` as an Eino-compatible tool.
2. Uncomment and complete `agents/pr_reviewer.go`.
3. Wire the agent into a real `ReviewExecutor` implementation.
