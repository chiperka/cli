package cloud

import "testing"

func TestOriginFromEnv(t *testing.T) {
	t.Setenv("GITLAB_CI", "")
	if o := OriginFromEnv(); o != nil {
		t.Fatalf("outside CI: %+v", o)
	}
	for k, v := range map[string]string{
		"GITLAB_CI": "true", "CI_COMMIT_SHA": "abc", "CI_COMMIT_REF_NAME": "refs/merge-requests/7/head",
		"CI_MERGE_REQUEST_SOURCE_BRANCH_NAME": "feat/x", "CI_MERGE_REQUEST_IID": "7", "CI_COMMIT_AUTHOR": "Jan Novák <jan@example.com>",
	} {
		t.Setenv(k, v)
	}
	o := OriginFromEnv()
	if o == nil || o.Branch != "feat/x" || o.MergeRequest != "7" || o.CommitAuthor != "Jan Novák" || o.Commit != "abc" {
		t.Fatalf("got %+v", o)
	}
}
