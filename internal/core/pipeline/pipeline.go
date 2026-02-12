// Author: Kaviru Hapuarachchi
// GitHub: https://github.com/kavirubc
// Created: 2026-02-02
// Last Modified: 2026-02-04

// Package pipeline provides the core pipeline engine for Simili-Bot.
// It defines the Step interface and Context structure used by all pipeline steps.
package pipeline

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/similigh/simili-bot/internal/core/config"
)

// ErrSkipPipeline indicates that the pipeline should stop gracefully.
// This is not an error condition, just an early exit (e.g., cooldown, disabled repo).
var ErrSkipPipeline = errors.New("skip remaining pipeline steps")

// Step defines the interface that all pipeline steps must implement.
type Step interface {
	// Name returns the unique identifier for this step.
	Name() string

	// Run executes the step's logic.
	// It should return ErrSkipPipeline to stop the pipeline gracefully,
	// or any other error to indicate failure.
	Run(ctx *Context) error
}

// Issue represents a GitHub issue being processed.
type Issue struct {
	Org           string
	Repo          string
	Number        int
	Title         string
	Body          string
	State         string // "open" or "closed"
	Labels        []string
	Author        string
	URL           string
	CreatedAt     time.Time // When the issue was created
	EventType     string    // "issues" or "issue_comment"
	EventAction   string    // "opened", "edited", "transferred", "closed", etc.
	CommentBody   string
	CommentAuthor string
}

// PullRequest represents a GitHub pull request being processed.
type PullRequest struct {
	Org           string
	Repo          string
	Number        int
	Title         string
	Body          string
	State         string // "open", "closed", or "merged"
	Labels        []string
	Author        string
	URL           string
	CreatedAt     time.Time
	EventType     string // "pull_request" or "pull_request_review_comment"
	EventAction   string // "opened", "edited", "closed", "synchronize", etc.
	CommentBody   string
	CommentAuthor string

	// PR-specific fields
	BaseBranch    string // Target branch (e.g., "main")
	HeadBranch    string // Source branch (e.g., "feature/foo")
	HeadSHA       string // Latest commit SHA
	IsDraft       bool
	Mergeable     bool
	Additions     int // Lines added
	Deletions     int // Lines deleted
	ChangedFiles  int // Number of files changed
}

// Result holds the accumulated results from pipeline execution.
type Result struct {
	IssueNumber     int
	Skipped         bool
	SkipReason      string
	SimilarFound    []SimilarIssue
	TransferTarget  string
	Transferred     bool
	CommentPosted   bool
	Indexed         bool
	SuggestedLabels []string
	LabelsApplied   []string
	Errors          []string

	// Quality assessment
	QualityScore  float64  `json:"quality_score"`
	QualityIssues []string `json:"quality_issues"`

	// Transfer routing
	TransferConfidence float64 `json:"transfer_confidence"`
	TransferReason     string  `json:"transfer_reason"`

	// Duplicate detection
	IsDuplicate         bool    `json:"is_duplicate"`
	DuplicateOf         int     `json:"duplicate_of"`
	DuplicateConfidence float64 `json:"duplicate_confidence"`
	DuplicateReason     string  `json:"duplicate_reason,omitempty"`
}

// SimilarIssue represents an issue found to be similar.
type SimilarIssue struct {
	Number     int
	Title      string
	Body       string // Full text content from vector DB (may include title prefix)
	URL        string
	Similarity float64
	State      string
}

// SimilarPR represents a pull request found to be similar.
type SimilarPR struct {
	Number     int
	Title      string
	Body       string
	URL        string
	Similarity float64
	State      string // "open", "closed", or "merged"
	BaseBranch string
	HeadBranch string
}

// Context carries data through the pipeline steps.
type Context struct {
	// Ctx is the Go context for cancellation and timeouts.
	Ctx context.Context

	// Issue is the issue being processed (nil if processing a PR).
	Issue *Issue

	// PullRequest is the PR being processed (nil if processing an issue).
	PullRequest *PullRequest

	// Config is the loaded configuration.
	Config *config.Config

	// Result accumulates the processing results.
	Result *Result

	// SimilarIssues holds similar issues found by the similarity step.
	SimilarIssues []SimilarIssue

	// SimilarPRs holds similar PRs found by the similarity step.
	SimilarPRs []SimilarPR

	// TransferTarget is the target repo if a transfer is determined.
	TransferTarget string

	// Metadata allows steps to pass arbitrary data to subsequent steps.
	Metadata map[string]interface{}
}

// NewContext creates a new pipeline context for an issue.
func NewContext(ctx context.Context, issue *Issue, cfg *config.Config) *Context {
	return &Context{
		Ctx:      ctx,
		Issue:    issue,
		Config:   cfg,
		Result:   &Result{IssueNumber: issue.Number},
		Metadata: make(map[string]interface{}),
	}
}

// NewPRContext creates a new pipeline context for a pull request.
func NewPRContext(ctx context.Context, pr *PullRequest, cfg *config.Config) *Context {
	return &Context{
		Ctx:         ctx,
		PullRequest: pr,
		Config:      cfg,
		Result:      &Result{IssueNumber: pr.Number}, // PRs use the same number space
		Metadata:    make(map[string]interface{}),
	}
}

// IsPullRequest returns true if the context is processing a PR.
func (c *Context) IsPullRequest() bool {
	return c.PullRequest != nil
}

// IsIssue returns true if the context is processing an issue.
func (c *Context) IsIssue() bool {
	return c.Issue != nil
}

// GetNumber returns the issue or PR number.
func (c *Context) GetNumber() int {
	if c.PullRequest != nil {
		return c.PullRequest.Number
	}
	if c.Issue != nil {
		return c.Issue.Number
	}
	return 0
}

// GetTitle returns the issue or PR title.
func (c *Context) GetTitle() string {
	if c.PullRequest != nil {
		return c.PullRequest.Title
	}
	if c.Issue != nil {
		return c.Issue.Title
	}
	return ""
}

// GetBody returns the issue or PR body.
func (c *Context) GetBody() string {
	if c.PullRequest != nil {
		return c.PullRequest.Body
	}
	if c.Issue != nil {
		return c.Issue.Body
	}
	return ""
}

// GetOrg returns the org for the issue or PR.
func (c *Context) GetOrg() string {
	if c.PullRequest != nil {
		return c.PullRequest.Org
	}
	if c.Issue != nil {
		return c.Issue.Org
	}
	return ""
}

// GetRepo returns the repo for the issue or PR.
func (c *Context) GetRepo() string {
	if c.PullRequest != nil {
		return c.PullRequest.Repo
	}
	if c.Issue != nil {
		return c.Issue.Repo
	}
	return ""
}

// Pipeline executes a sequence of steps.
type Pipeline struct {
	steps []Step
}

// New creates a new pipeline with the given steps.
func New(steps ...Step) *Pipeline {
	return &Pipeline{steps: steps}
}

// Run executes all steps in order.
// Stops on the first error (unless it's ErrSkipPipeline, which is graceful).
func (p *Pipeline) Run(ctx *Context) error {
	for _, step := range p.steps {
		if err := step.Run(ctx); err != nil {
			if errors.Is(err, ErrSkipPipeline) {
				// Graceful early exit
				return nil
			}
			return fmt.Errorf("step '%s' failed: %w", step.Name(), err)
		}
	}
	return nil
}

// AddStep appends a step to the pipeline.
func (p *Pipeline) AddStep(step Step) {
	p.steps = append(p.steps, step)
}

// Steps returns the list of steps (for introspection).
func (p *Pipeline) Steps() []Step {
	return p.steps
}
