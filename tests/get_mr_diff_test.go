package tests

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"task-manager/internal/integrations/gitlab"
	"testing"
)

func TestGitLabService_FetchMergeRequestChanges(t *testing.T) {
	t.Parallel()

	var gotPath string
	var gotToken string

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotToken = r.Header.Get("Private-Token")

		if gotPath != "/api/v4/projects/42/merge_requests/7/changes" {
			t.Fatalf("unexpected path: %s", gotPath)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"id": 1,
			"iid": 7,
			"project_id": 42,
			"title": "Add diff support",
			"state": "opened",
			"target_branch": "main",
			"source_branch": "feature/diff",
			"changes": [
				{
					"old_path": "old.txt",
					"new_path": "new.txt",
					"new_file": false,
					"renamed_file": true,
					"deleted_file": false,
					"diff": "--- a/old.txt\n+++ b/new.txt"
				}
			],
			"overflow": false,
			"changes_count": "1"
		}`))
	}))
	defer srv.Close()

	svc := gitlab.GitLabService{
		BaseUrl:      srv.URL,
		PrivateToken: "test-token",
		RepoId:       42,
	}

	res, err := svc.FetchMergeRequestChanges(7)
	if err != nil {
		t.Fatalf("FetchMergeRequestChanges returned error: %v", err)
	}

	if gotToken != "test-token" {
		t.Fatalf("unexpected token header: %s", gotToken)
	}

	if res.IID != 7 || res.ProjectID != 42 {
		t.Fatalf("unexpected response metadata: %+v", res)
	}

	if len(res.Changes) != 1 {
		t.Fatalf("expected 1 change, got %d", len(res.Changes))
	}

	ch := res.Changes[0]
	if ch.OldPath != "old.txt" || ch.NewPath != "new.txt" {
		t.Fatalf("unexpected change paths: %+v", ch)
	}
	if !ch.RenamedFile || ch.NewFile || ch.DeletedFile {
		t.Fatalf("unexpected change flags: %+v", ch)
	}
	if !strings.Contains(ch.Diff, "--- a/old.txt") {
		t.Fatalf("unexpected diff: %q", ch.Diff)
	}
}

func TestGitLabService_FetchMergeRequestRawDiff(t *testing.T) {
	t.Parallel()

	var gotPath string

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path

		if gotPath != "/api/v4/projects/42/merge_requests/7/raw_diffs" {
			t.Fatalf("unexpected path: %s", gotPath)
		}

		w.Header().Set("Content-Type", "text/plain")
		_, _ = w.Write([]byte(`diff --git a/old.txt b/new.txt
index 1111111..2222222 100644
--- a/old.txt
+++ b/new.txt
@@ -1 +1 @@
-old
+new
`))
	}))
	defer srv.Close()

	svc := gitlab.GitLabService{
		BaseUrl:      srv.URL,
		PrivateToken: "test-token",
		RepoId:       42,
	}

	rawDiff, err := svc.FetchMergeRequestRawDiff(7)
	if err != nil {
		t.Fatalf("FetchMergeRequestRawDiff returned error: %v", err)
	}

	if !strings.Contains(rawDiff, "diff --git a/old.txt b/new.txt") {
		t.Fatalf("unexpected raw diff: %q", rawDiff)
	}
}

func TestGitLabService_FetchMergeRequestDiff(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/v4/projects/42/merge_requests/7/changes":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{
				"id": 1,
				"iid": 7,
				"project_id": 42,
				"title": "Add diff support",
				"state": "opened",
				"target_branch": "main",
				"source_branch": "feature/diff",
				"changes": [
					{
						"old_path": "old.txt",
						"new_path": "new.txt",
						"new_file": false,
						"renamed_file": true,
						"deleted_file": false,
						"diff": "--- a/old.txt\n+++ b/new.txt"
					}
				],
				"overflow": false,
				"changes_count": "1"
			}`))
		case "/api/v4/projects/42/merge_requests/7/raw_diffs":
			w.Header().Set("Content-Type", "text/plain")
			_, _ = w.Write([]byte(`diff --git a/old.txt b/new.txt
--- a/old.txt
+++ b/new.txt
`))
		default:
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}
	}))
	defer srv.Close()

	svc := gitlab.GitLabService{
		BaseUrl:      srv.URL,
		PrivateToken: "test-token",
		RepoId:       42,
	}

	res, err := svc.FetchMergeRequestDiff(7)
	if err != nil {
		t.Fatalf("FetchMergeRequestDiff returned error: %v", err)
	}

	if res.ProjectID != 42 || res.MergeRequestIID != 7 {
		t.Fatalf("unexpected metadata: %+v", res)
	}

	if res.Title != "Add diff support" {
		t.Fatalf("unexpected title: %s", res.Title)
	}

	if len(res.Files) != 1 {
		t.Fatalf("expected 1 file, got %d", len(res.Files))
	}

	file := res.Files[0]
	if file.OldPath != "old.txt" || file.NewPath != "new.txt" {
		t.Fatalf("unexpected file paths: %+v", file)
	}
	if !file.RenamedFile {
		t.Fatalf("expected renamed file flag to be true")
	}

	if !strings.Contains(res.RawDiff, "diff --git a/old.txt b/new.txt") {
		t.Fatalf("unexpected raw diff: %q", res.RawDiff)
	}
}
