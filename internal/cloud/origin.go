package cloud

import (
	"os"
	"strings"
)

// Origin says which commit a run tests and which CI job started it, so that the
// hub can link to them and compare the run with the default branch.
type Origin struct {
	RepositoryURL string `json:"repository_url,omitempty"`
	Commit        string `json:"commit,omitempty"`
	CommitTitle   string `json:"commit_title,omitempty"`
	CommitAuthor  string `json:"commit_author,omitempty"` // the name only, never the e-mail
	Branch        string `json:"branch,omitempty"`
	DefaultBranch string `json:"default_branch,omitempty"`
	MergeRequest  string `json:"merge_request,omitempty"`
	PipelineURL   string `json:"pipeline_url,omitempty"`
	JobURL        string `json:"job_url,omitempty"`
}

// OriginFromEnv reads the variables GitLab CI sets for every job. It returns nil
// elsewhere: a local run can hold uncommitted changes, so no commit describes it.
func OriginFromEnv() *Origin {
	if os.Getenv("GITLAB_CI") != "true" || os.Getenv("CI_COMMIT_SHA") == "" {
		return nil
	}
	o := &Origin{
		RepositoryURL: os.Getenv("CI_PROJECT_URL"),
		Commit:        os.Getenv("CI_COMMIT_SHA"),
		CommitTitle:   os.Getenv("CI_COMMIT_TITLE"),
		Branch:        os.Getenv("CI_COMMIT_REF_NAME"),
		DefaultBranch: os.Getenv("CI_DEFAULT_BRANCH"),
		MergeRequest:  os.Getenv("CI_MERGE_REQUEST_IID"),
		PipelineURL:   os.Getenv("CI_PIPELINE_URL"),
		JobURL:        os.Getenv("CI_JOB_URL"),
	}
	if b := os.Getenv("CI_MERGE_REQUEST_SOURCE_BRANCH_NAME"); b != "" {
		o.Branch = b
	}
	name, _, _ := strings.Cut(os.Getenv("CI_COMMIT_AUTHOR"), "<")
	o.CommitAuthor = strings.TrimSpace(name)
	return o
}
