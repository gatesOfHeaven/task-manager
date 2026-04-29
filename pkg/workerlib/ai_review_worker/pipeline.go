package ai_review_worker

import (
	"context"
	"fmt"
	"task-manager/internal/db"
	"task-manager/internal/integrations/gitlab"
	"task-manager/pkg/dblib"
	"task-manager/pkg/llmlib"
)

type Input struct {
	PRID            string
	UserID          string
	RepositoryID    int32
	MergeRequestIID int32
}

type Pipeline interface {
	Run(ctx context.Context, input Input) (Result, error)
}

type MRContextFetcher interface {
	FetchMergeRequestContext(repoID int32, iid int32) (gitlab.MergeRequestContext, error)
}

type ReviewExecutor interface {
	Execute(ctx context.Context, input llmlib.PRReviewInput) (llmlib.AIReviewResponse, error)
}

type ReviewPipeline struct {
	Persister Persister
	Reviewer  ReviewExecutor
	// Fetcher overrides GitLab context fetching when set. Used in tests to avoid
	// real HTTP calls; in production it is nil and credentials are resolved from DB.
	Fetcher MRContextFetcher
}

func (p ReviewPipeline) Run(ctx context.Context, input Input) (Result, error) {
	if p.Persister == nil {
		return Result{}, fmt.Errorf("persister is nil")
	}
	if p.Reviewer == nil {
		return Result{}, fmt.Errorf("review executor is nil")
	}

	var mrCtx gitlab.MergeRequestContext

	if p.Fetcher != nil {
		var err error
		mrCtx, err = p.Fetcher.FetchMergeRequestContext(input.RepositoryID, input.MergeRequestIID)
		if err != nil {
			return Result{}, err
		}
	} else {
		repoCtx, err := p.Persister.GetRepositoryContextByPRID(ctx, input.PRID)
		if err != nil {
			return Result{}, fmt.Errorf("get repository context: %w", err)
		}

		var glService gitlab.GitLabService
		if repoCtx.Repository.SecretKey.Valid {
			glService = gitlab.GitLabService{
				BaseUrl:      repoCtx.Repository.GithostUrl,
				PrivateToken: repoCtx.Repository.SecretKey.String,
				RepoId:       repoCtx.Repository.InternalID,
			}
		} else {
			userID, err := parseUUID(input.UserID)
			if err != nil {
				return Result{}, fmt.Errorf("parse user id: %w", err)
			}
			account, err := dblib.Queries().GetOAuthAccountByUserAndProvider(ctx, db.GetOAuthAccountByUserAndProviderParams{
				UserID:   userID,
				Provider: "gitlab",
			})
			if err != nil {
				return Result{}, fmt.Errorf("get oauth account for gitlab: %w", err)
			}
			glService = gitlab.GitLabService{
				BaseUrl:    repoCtx.Repository.GithostUrl,
				OAuthToken: account.AccessToken,
				RepoId:     repoCtx.Repository.InternalID,
			}
		}

		mrCtx, err = glService.FetchMergeRequestContext(input.RepositoryID, input.MergeRequestIID)
		if err != nil {
			return Result{}, err
		}
	}

	diffFiles := make([]llmlib.DiffFile, 0, len(mrCtx.Files))
	for _, f := range mrCtx.Files {
		df := llmlib.DiffFile{
			Path:        f.NewPath,
			OldPath:     f.OldPath,
			IsNew:       f.NewFile,
			IsDeleted:   f.DeletedFile,
			IsRenamed:   f.RenamedFile,
			IsGenerated: f.GeneratedFile,
			IsCollapsed: f.Collapsed,
			IsTooLarge:  f.TooLarge,
			Diff:        f.Diff,
		}
		if !f.TooLarge && !f.Collapsed {
			df.ValidLines = llmlib.ParseDiffFileLines(f.Diff)
		}
		diffFiles = append(diffFiles, df)
	}

	reviewInput := llmlib.PRReviewInput{
		PRTitle:         mrCtx.Title,
		PRDescription:   mrCtx.Description,
		SourceBranch:    mrCtx.SourceBranch,
		TargetBranch:    mrCtx.TargetBranch,
		Diff:            mrCtx.RawDiff,
		Files:           diffFiles,
		TaskDescription: "",
	}

	reviewResp, err := p.Reviewer.Execute(ctx, reviewInput)
	if err != nil {
		return Result{}, err
	}

	result := Result{
		Summary:    reviewResp.Summary,
		Comments:   make([]Comment, 0, len(reviewResp.Comments)),
		TokensUsed: reviewResp.TokensUsed,
	}

	for _, c := range reviewResp.Comments {
		result.Comments = append(result.Comments, Comment{
			FilePath: c.FilePath,
			Line:     c.Line,
			Comment:  c.Comment,
		})
	}

	return result, nil
}
