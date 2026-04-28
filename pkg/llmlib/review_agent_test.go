package llmlib

import (
	"context"
	"errors"
	"testing"

	"github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/schema"
	"github.com/stretchr/testify/require"
)

// fakeChatModel implements model.ToolCallingChatModel for tests.
type fakeChatModel struct {
	generateFunc func(ctx context.Context, input []*schema.Message, opts ...model.Option) (*schema.Message, error)
}

func (m *fakeChatModel) Generate(ctx context.Context, input []*schema.Message, opts ...model.Option) (*schema.Message, error) {
	return m.generateFunc(ctx, input, opts...)
}

func (m *fakeChatModel) Stream(_ context.Context, _ []*schema.Message, _ ...model.Option) (*schema.StreamReader[*schema.Message], error) {
	return nil, nil
}

func (m *fakeChatModel) WithTools(_ []*schema.ToolInfo) (model.ToolCallingChatModel, error) {
	return m, nil
}

// ---- extractJSON ----

func TestExtractJSON(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "plain JSON",
			input: `{"summary":"ok","state":"approved","comments":[]}`,
			want:  `{"summary":"ok","state":"approved","comments":[]}`,
		},
		{
			name:  "json code block",
			input: "```json\n{\"summary\":\"ok\"}\n```",
			want:  `{"summary":"ok"}`,
		},
		{
			name:  "plain code block",
			input: "```\n{\"summary\":\"ok\"}\n```",
			want:  `{"summary":"ok"}`,
		},
		{
			name:  "prose before and after",
			input: "Here is the review:\n{\"summary\":\"ok\"}\nDone.",
			want:  `{"summary":"ok"}`,
		},
		{
			name:  "nested JSON (outermost braces)",
			input: `{"summary":"ok","comments":[{"file_path":"a.go","line":1,"comment":"x"}]}`,
			want:  `{"summary":"ok","comments":[{"file_path":"a.go","line":1,"comment":"x"}]}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			require.Equal(t, tt.want, extractJSON(tt.input))
		})
	}
}

// ---- validateComments ----

func TestValidateComments(t *testing.T) {
	t.Parallel()

	files := []DiffFile{
		{Path: "main.go", ValidLines: []int{10, 11, 12}},
		{Path: "pkg/foo.go", ValidLines: []int{1, 2, 3}},
		{Path: "large.go", IsTooLarge: true, ValidLines: nil},
	}

	tests := []struct {
		name     string
		comments []AIComment
		want     []AIComment
	}{
		{
			name:     "valid line is kept",
			comments: []AIComment{{FilePath: "main.go", Line: 11, Comment: "x"}},
			want:     []AIComment{{FilePath: "main.go", Line: 11, Comment: "x"}},
		},
		{
			name:     "invalid line is dropped",
			comments: []AIComment{{FilePath: "main.go", Line: 99, Comment: "hallucinated"}},
			want:     []AIComment{},
		},
		{
			name:     "line 0 is always kept as file-level comment",
			comments: []AIComment{{FilePath: "large.go", Line: 0, Comment: "large file note"}},
			want:     []AIComment{{FilePath: "large.go", Line: 0, Comment: "large file note"}},
		},
		{
			name:     "file not in PR is dropped",
			comments: []AIComment{{FilePath: "nonexistent.go", Line: 5, Comment: "x"}},
			want:     []AIComment{},
		},
		{
			name: "mixed: valid kept, invalid dropped",
			comments: []AIComment{
				{FilePath: "main.go", Line: 10, Comment: "good"},
				{FilePath: "main.go", Line: 50, Comment: "bad line"},
				{FilePath: "pkg/foo.go", Line: 2, Comment: "good"},
				{FilePath: "ghost.go", Line: 1, Comment: "unknown file"},
				{FilePath: "main.go", Line: 0, Comment: "file-level"},
			},
			want: []AIComment{
				{FilePath: "main.go", Line: 10, Comment: "good"},
				{FilePath: "pkg/foo.go", Line: 2, Comment: "good"},
				{FilePath: "main.go", Line: 0, Comment: "file-level"},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := validateComments(tt.comments, files)
			require.Equal(t, tt.want, got)
		})
	}
}

// ---- InvokeReview ----

func TestInvokeReview_Success(t *testing.T) {
	t.Parallel()

	input := PRReviewInput{
		PRTitle:      "feat: add login",
		SourceBranch: "feature/login",
		TargetBranch: "main",
		Files: []DiffFile{
			{Path: "auth.go", Diff: "@@ -0,0 +1,3 @@\n+func Login() {}\n+func Logout() {}\n+\n", ValidLines: []int{1, 2, 3}},
		},
	}

	cm := &fakeChatModel{
		generateFunc: func(_ context.Context, msgs []*schema.Message, _ ...model.Option) (*schema.Message, error) {
			require.Len(t, msgs, 2)
			require.Equal(t, schema.System, msgs[0].Role)
			require.Equal(t, schema.User, msgs[1].Role)
			require.Contains(t, msgs[1].Content, "feat: add login")
			require.Contains(t, msgs[1].Content, "feature/login")
			require.Contains(t, msgs[1].Content, "auth.go")

			return &schema.Message{
				Role:    schema.Assistant,
				Content: `{"summary":"looks good","state":"approved","comments":[{"file_path":"auth.go","line":2,"comment":"add a comment here"}]}`,
			}, nil
		},
	}

	resp, err := InvokeReview(context.Background(), cm, input)
	require.NoError(t, err)
	require.Equal(t, "looks good", resp.Summary)
	require.Equal(t, "approved", resp.State)
	require.Len(t, resp.Comments, 1)
	require.Equal(t, "auth.go", resp.Comments[0].FilePath)
	require.Equal(t, 2, resp.Comments[0].Line)
}

func TestInvokeReview_DropsHallucinatedLines(t *testing.T) {
	t.Parallel()

	input := PRReviewInput{
		Files: []DiffFile{
			{Path: "main.go", ValidLines: []int{10, 11, 12}},
		},
	}

	cm := &fakeChatModel{
		generateFunc: func(_ context.Context, _ []*schema.Message, _ ...model.Option) (*schema.Message, error) {
			return &schema.Message{
				Content: `{"summary":"x","state":"commented","comments":[
					{"file_path":"main.go","line":11,"comment":"valid"},
					{"file_path":"main.go","line":99,"comment":"hallucinated line"},
					{"file_path":"ghost.go","line":5,"comment":"unknown file"}
				]}`,
			}, nil
		},
	}

	resp, err := InvokeReview(context.Background(), cm, input)
	require.NoError(t, err)
	require.Len(t, resp.Comments, 1)
	require.Equal(t, 11, resp.Comments[0].Line)
	require.Equal(t, "valid", resp.Comments[0].Comment)
}

func TestInvokeReview_JSONInMarkdownBlock(t *testing.T) {
	t.Parallel()

	input := PRReviewInput{
		Files: []DiffFile{{Path: "a.go", ValidLines: []int{1, 2}}},
	}

	cm := &fakeChatModel{
		generateFunc: func(_ context.Context, _ []*schema.Message, _ ...model.Option) (*schema.Message, error) {
			return &schema.Message{
				Content: "Here is the review:\n```json\n{\"summary\":\"ok\",\"state\":\"approved\",\"comments\":[]}\n```\nDone.",
			}, nil
		},
	}

	resp, err := InvokeReview(context.Background(), cm, input)
	require.NoError(t, err)
	require.Equal(t, "ok", resp.Summary)
	require.Equal(t, "approved", resp.State)
}

func TestInvokeReview_ModelError(t *testing.T) {
	t.Parallel()

	cm := &fakeChatModel{
		generateFunc: func(_ context.Context, _ []*schema.Message, _ ...model.Option) (*schema.Message, error) {
			return nil, errors.New("rate limited")
		},
	}

	_, err := InvokeReview(context.Background(), cm, PRReviewInput{})
	require.Error(t, err)
	require.Contains(t, err.Error(), "rate limited")
}

func TestInvokeReview_BadJSON(t *testing.T) {
	t.Parallel()

	cm := &fakeChatModel{
		generateFunc: func(_ context.Context, _ []*schema.Message, _ ...model.Option) (*schema.Message, error) {
			return &schema.Message{Content: "I cannot provide a review at this time."}, nil
		},
	}

	_, err := InvokeReview(context.Background(), cm, PRReviewInput{})
	require.Error(t, err)
	require.Contains(t, err.Error(), "parse review response")
}

func TestInvokeReview_PRDescriptionInPrompt(t *testing.T) {
	t.Parallel()

	input := PRReviewInput{
		PRTitle:       "fix: null ptr",
		PRDescription: "Fixes the crash in auth module",
		TaskDescription: "TASK-42: handle nil session",
	}

	cm := &fakeChatModel{
		generateFunc: func(_ context.Context, msgs []*schema.Message, _ ...model.Option) (*schema.Message, error) {
			userMsg := msgs[1].Content
			require.Contains(t, userMsg, "Fixes the crash in auth module")
			require.Contains(t, userMsg, "TASK-42: handle nil session")

			return &schema.Message{
				Content: `{"summary":"ok","state":"approved","comments":[]}`,
			}, nil
		},
	}

	_, err := InvokeReview(context.Background(), cm, input)
	require.NoError(t, err)
}
