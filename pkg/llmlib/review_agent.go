package llmlib

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"task-manager/pkg/llmlib/prompts"

	"github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/schema"
)

// codeBlockRe strips markdown code fences from LLM output.
var codeBlockRe = regexp.MustCompile("(?s)```(?:json)?\n?(.*?)```")

// InvokeReview sends the full PR context to the model in a single Generate call
// and returns a validated AIReviewResponse. Line citations that fall outside the
// pre-parsed ValidLines for each file are dropped by validateComments.
func InvokeReview(ctx context.Context, cm model.ToolCallingChatModel, input PRReviewInput) (*AIReviewResponse, error) {
	msgs := []*schema.Message{
		{Role: schema.System, Content: prompts.PRReviewSystemPrompt},
		{Role: schema.User, Content: buildUserMessage(input)},
	}

	result, err := cm.Generate(ctx, msgs)
	if err != nil {
		return nil, fmt.Errorf("generate review: %w", err)
	}

	raw := extractJSON(result.Content)
	var resp AIReviewResponse
	if err := json.Unmarshal([]byte(raw), &resp); err != nil {
		return nil, fmt.Errorf("parse review response (raw: %q): %w", truncate(raw, 300), err)
	}

	if result.ResponseMeta != nil && result.ResponseMeta.Usage != nil {
		resp.TokensUsed = result.ResponseMeta.Usage.TotalTokens
	}

	resp.Comments = validateComments(resp.Comments, input.Files)
	return &resp, nil
}

func buildUserMessage(input PRReviewInput) string {
	var b strings.Builder

	fmt.Fprintf(&b, "## Merge Request: %s\n", input.PRTitle)
	fmt.Fprintf(&b, "**Branches:** `%s` → `%s`\n", input.SourceBranch, input.TargetBranch)

	if input.PRDescription != "" {
		fmt.Fprintf(&b, "\n**Description:**\n%s\n", input.PRDescription)
	}

	if input.TaskDescription != "" {
		fmt.Fprintf(&b, "\n**Linked Task:**\n%s\n", input.TaskDescription)
	}

	fmt.Fprintf(&b, "\n## Changed Files (%d)\n\n", len(input.Files))

	for _, f := range input.Files {
		writeFileDiff(&b, f)
	}

	return b.String()
}

func writeFileDiff(b *strings.Builder, f DiffFile) {
	switch {
	case f.IsDeleted:
		fmt.Fprintf(b, "### [DELETED] %s\n\n", f.Path)
		return
	case f.IsNew:
		fmt.Fprintf(b, "### [NEW] %s\n", f.Path)
	case f.IsRenamed:
		fmt.Fprintf(b, "### [RENAMED] %s → %s\n", f.OldPath, f.Path)
	default:
		fmt.Fprintf(b, "### %s\n", f.Path)
	}

	if f.IsGenerated {
		fmt.Fprintf(b, "_Auto-generated — skip_\n\n")
		return
	}

	if f.IsTooLarge {
		fmt.Fprintf(b, "_Too large to display — use line 0 for any file-level comment_\n\n")
		return
	}

	if f.IsCollapsed {
		fmt.Fprintf(b, "_Diff collapsed — use line 0 for any file-level comment_\n\n")
		return
	}

	if f.Diff == "" {
		fmt.Fprintf(b, "_No diff content_\n\n")
		return
	}

	lineStrs := make([]string, len(f.ValidLines))
	for i, l := range f.ValidLines {
		lineStrs[i] = strconv.Itoa(l)
	}
	fmt.Fprintf(b, "**Valid line numbers:** %s\n\n", strings.Join(lineStrs, ", "))
	fmt.Fprintf(b, "```diff\n%s\n```\n\n", f.Diff)
}

// extractJSON strips markdown code fences and returns the outermost JSON object.
func extractJSON(content string) string {
	if m := codeBlockRe.FindStringSubmatch(content); m != nil {
		content = m[1]
	}
	start := strings.Index(content, "{")
	end := strings.LastIndex(content, "}")
	if start >= 0 && end > start {
		return strings.TrimSpace(content[start : end+1])
	}
	return strings.TrimSpace(content)
}

// validateComments drops any AIComment whose Line is not in the file's ValidLines.
// Line == 0 is always kept as a file-level comment.
func validateComments(comments []AIComment, files []DiffFile) []AIComment {
	validLines := make(map[string]map[int]struct{}, len(files))
	for _, f := range files {
		set := make(map[int]struct{}, len(f.ValidLines))
		for _, l := range f.ValidLines {
			set[l] = struct{}{}
		}
		validLines[f.Path] = set
	}

	result := make([]AIComment, 0, len(comments))
	for _, c := range comments {
		if c.Line == 0 {
			result = append(result, c)
			continue
		}
		lines, ok := validLines[c.FilePath]
		if !ok {
			continue
		}
		if _, valid := lines[c.Line]; valid {
			result = append(result, c)
		}
	}
	return result
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "..."
}
