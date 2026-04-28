package llmlib

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestParseDiffFileLines(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		diff  string
		want  []int
	}{
		{
			name: "empty diff",
			diff: "",
			want: nil,
		},
		{
			name: "new file — all added lines",
			diff: "@@ -0,0 +1,3 @@\n+func main() {}\n+\n+var x = 1\n",
			want: []int{1, 2, 3},
		},
		{
			name: "modified file — mix of context, added, removed",
			// @@ -10,6 +10,7 @@: 6 old lines → 7 new lines starting at 10
			diff: "@@ -10,6 +10,7 @@\n ctx1\n ctx2\n-old\n+new1\n+new2\n ctx3\n ctx4\n",
			want: []int{10, 11, 12, 13, 14, 15},
		},
		{
			name: "multiple hunks",
			diff: "@@ -1,2 +1,2 @@\n-old\n+new\n ctx\n@@ -10,1 +10,2 @@\n ctx2\n+extra\n",
			want: []int{1, 2, 10, 11},
		},
		{
			name: "only deletions — no new-file lines",
			diff: "@@ -1,3 +0,0 @@\n-line1\n-line2\n-line3\n",
			want: nil,
		},
		{
			name: "no newline at end of file marker is skipped",
			diff: "@@ -1,1 +1,1 @@\n-old\n+new\n\\ No newline at end of file\n",
			want: []int{1},
		},
		{
			name: "hunk with no count suffix (single-line hunk)",
			// @@ -5 +5 @@ is valid shorthand for @@ -5,1 +5,1 @@
			diff: "@@ -5 +5 @@\n-old\n+new\n",
			want: []int{5},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := ParseDiffFileLines(tt.diff)
			require.Equal(t, tt.want, got)
		})
	}
}
