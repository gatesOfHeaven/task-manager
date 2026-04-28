package llmlib

import (
	"bufio"
	"regexp"
	"strconv"
	"strings"
)

// hunkHeaderRe matches unified diff hunk headers: @@ -old_start[,count] +new_start[,count] @@
var hunkHeaderRe = regexp.MustCompile(`^@@ -\d+(?:,\d+)? \+(\d+)(?:,\d+)? @@`)

// ParseDiffFileLines parses a per-file unified diff fragment and returns all
// valid new-file line numbers: added lines (+) and unchanged context lines ( ).
// Removed lines (-) are excluded because they don't exist in the new file.
// Returns nil for an empty or unparseable diff.
func ParseDiffFileLines(diff string) []int {
	var result []int
	newLine := 0
	inHunk := false

	scanner := bufio.NewScanner(strings.NewReader(diff))
	for scanner.Scan() {
		line := scanner.Text()

		if m := hunkHeaderRe.FindStringSubmatch(line); m != nil {
			start, _ := strconv.Atoi(m[1])
			newLine = start
			inHunk = true
			continue
		}

		if !inHunk {
			continue
		}

		switch {
		case strings.HasPrefix(line, "+"):
			result = append(result, newLine)
			newLine++
		case strings.HasPrefix(line, " "):
			result = append(result, newLine)
			newLine++
		case strings.HasPrefix(line, "-"):
			// old-file line only — do not advance newLine
		case strings.HasPrefix(line, `\`):
			// "No newline at end of file" marker — skip
		}
	}

	return result
}
