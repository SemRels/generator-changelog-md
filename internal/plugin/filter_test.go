package plugin

import (
	"reflect"
	"strings"
	"testing"
)

func TestFilterCommits(t *testing.T) {
	commits := []string{
		"feat: add thing",
		"Merge remote-tracking branch 'origin/master'",
		"Merge pull request #12 from foo/bar",
		"Merge branch 'x' into 'main'",
		"Merge sort implementation",
		"fixed a bug",
		"chore!: drop go 1.20",
		"tidy\n\nBREAKING CHANGE: removed flag",
	}
	tests := []struct {
		name string
		opts GenerateOptions
		want []string
	}{
		{"none", GenerateOptions{}, commits},
		{"skip merges", GenerateOptions{SkipMergeCommits: true}, []string{
			"feat: add thing", "Merge sort implementation", "fixed a bug", "chore!: drop go 1.20", "tidy\n\nBREAKING CHANGE: removed flag",
		}},
		{"conventional only", GenerateOptions{ConventionalOnly: true}, []string{
			"feat: add thing", "chore!: drop go 1.20", "tidy\n\nBREAKING CHANGE: removed flag",
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := filterCommits(commits, tt.opts); !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestDefaultOptionsSkipMergeCommits(t *testing.T) {
	opts := DefaultGenerateOptions()
	if !opts.SkipMergeCommits || opts.ConventionalOnly {
		t.Fatalf("unexpected defaults: %+v", opts)
	}
}

func TestGenerateSkipsMergeCommits(t *testing.T) {
	ctx := ReleaseContext{Version: "1.0.0", Commits: []string{"feat: add thing", "Merge remote-tracking branch 'origin/master'"}}
	g := New()
	if out := g.Generate(ctx); strings.Contains(out, "Merge remote-tracking") {
		t.Fatalf("merge commit leaked into default output:\n%s", out)
	}
	opts := DefaultGenerateOptions()
	opts.SkipMergeCommits = false
	if out := g.Generate(ctx, opts); !strings.Contains(out, "Merge remote-tracking") {
		t.Fatalf("merge commit missing when option disabled:\n%s", out)
	}
}
