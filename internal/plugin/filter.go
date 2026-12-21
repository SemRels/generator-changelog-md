package plugin

import (
	"regexp"
	"strings"
)

// mergeCommitPattern matches the subject lines git, GitHub and GitLab generate
// for merge commits. It is deliberately narrow so that ordinary commits whose
// subject merely starts with the word "Merge" are not dropped.
var mergeCommitPattern = regexp.MustCompile(
	`^Merge (?:branch|branches|pull request|remote-tracking branch|remote branch|tag|commit|changes|refs/|[0-9a-f]{7,40} into )`,
)

// isMergeCommit reports whether the commit message is an automatic merge commit.
func isMergeCommit(commit string) bool {
	return mergeCommitPattern.MatchString(strings.TrimSpace(firstLine(strings.TrimSpace(commit))))
}

// isConventionalCommit reports whether the commit has a Conventional Commits
// header or carries a breaking change.
func isConventionalCommit(commit string) bool {
	trimmed := strings.TrimSpace(commit)
	if conventionalHeaderPattern.MatchString(firstLine(trimmed)) {
		return true
	}
	_, breaking := breakingChangeText(trimmed)
	return breaking
}

// filterCommits drops commits according to the SkipMergeCommits and
// ConventionalOnly options. It never modifies the input slice.
func filterCommits(commits []string, options GenerateOptions) []string {
	if !options.SkipMergeCommits && !options.ConventionalOnly {
		return commits
	}
	filtered := make([]string, 0, len(commits))
	for _, commit := range commits {
		if options.SkipMergeCommits && isMergeCommit(commit) {
			continue
		}
		if options.ConventionalOnly && !isConventionalCommit(commit) {
			continue
		}
		filtered = append(filtered, commit)
	}
	return filtered
}
