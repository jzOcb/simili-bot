// Author: Kaviru Hapuarachchi
// GitHub: https://github.com/kavirubc
// Created: 2026-02-02
// Last Modified: 2026-02-04

// Package steps provides the triage step.
package steps

import (
	"fmt"
	"log"

	"github.com/similigh/simili-bot/internal/core/pipeline"
	"github.com/similigh/simili-bot/internal/integrations/gemini"
)

// Triage uses LLM to suggest labels for the issue.
type Triage struct {
	llm *gemini.LLMClient
}

// NewTriage creates a new triage step.
func NewTriage(deps *pipeline.Dependencies) *Triage {
	return &Triage{
		llm: deps.LLMClient,
	}
}

// Name returns the step name.
func (s *Triage) Name() string {
	return "triage"
}

// Run analyzes the issue or PR for label suggestions.
// Quality assessment is now handled by the quality_checker step.
func (s *Triage) Run(ctx *pipeline.Context) error {
	if s.llm == nil {
		log.Printf("[triage] WARNING: No LLM client configured, skipping triage")
		return nil
	}

	// Handle PR triage
	if ctx.IsPullRequest() {
		return s.triagePR(ctx)
	}

	log.Printf("[triage] Analyzing issue #%d for labels", ctx.Issue.Number)

	// Convert pipeline.Issue to gemini.IssueInput
	input := &gemini.IssueInput{
		Title:  ctx.Issue.Title,
		Body:   ctx.Issue.Body,
		Author: ctx.Issue.Author,
		Labels: ctx.Issue.Labels,
	}

	result, err := s.llm.AnalyzeIssue(ctx.Ctx, input)
	if err != nil {
		log.Printf("[triage] Failed to analyze issue: %v (non-blocking)", err)
		return nil // Graceful degradation
	}

	ctx.Result.SuggestedLabels = result.SuggestedLabels
	log.Printf("[triage] Suggested labels: %v", result.SuggestedLabels)

	return nil
}

// triagePR analyzes a pull request for label suggestions.
func (s *Triage) triagePR(ctx *pipeline.Context) error {
	pr := ctx.PullRequest

	log.Printf("[triage] Analyzing PR #%d for labels", pr.Number)

	// Build PR-specific input with additional context
	prContext := ""
	if pr.BaseBranch != "" && pr.HeadBranch != "" {
		prContext = fmt.Sprintf("\nBranches: %s <- %s", pr.BaseBranch, pr.HeadBranch)
	}
	if pr.ChangedFiles > 0 {
		prContext += fmt.Sprintf("\nChanges: +%d/-%d lines in %d files", pr.Additions, pr.Deletions, pr.ChangedFiles)
	}
	if pr.IsDraft {
		prContext += "\nStatus: Draft PR"
	}

	input := &gemini.IssueInput{
		Title:  pr.Title,
		Body:   pr.Body + prContext,
		Author: pr.Author,
		Labels: pr.Labels,
	}

	result, err := s.llm.AnalyzeIssue(ctx.Ctx, input)
	if err != nil {
		log.Printf("[triage] Failed to analyze PR: %v (non-blocking)", err)
		return nil // Graceful degradation
	}

	ctx.Result.SuggestedLabels = result.SuggestedLabels
	log.Printf("[triage] Suggested labels for PR: %v", result.SuggestedLabels)

	return nil
}
