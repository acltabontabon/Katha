package gitlab

import (
	"strings"
	"testing"

	"github.com/acltabontabon/katha/internal/source"
)

func TestCommitOwnershipOutcome_emailMatchesIdentity(t *testing.T) {
	t.Parallel()
	u := source.GitLabCurrentUser{ID: 1, Email: "Alice@Company.COM", PublicEmail: ""}
	id := identityEmailSet(u)
	al := aliasEmailSet(nil)
	c := source.NormalizedCommit{AuthorEmail: "alice@company.com", CommitterEmail: ""}
	inc, notMine, unk := commitOwnershipOutcome(c, id, al)
	if !inc || notMine || unk {
		t.Fatalf("want included; got inc=%v notMine=%v unk=%v", inc, notMine, unk)
	}
}

func TestCommitOwnershipOutcome_publicEmail(t *testing.T) {
	t.Parallel()
	u := source.GitLabCurrentUser{ID: 1, Email: "", PublicEmail: "Public@GitLab.COM"}
	id := identityEmailSet(u)
	c := source.NormalizedCommit{AuthorEmail: "", CommitterEmail: "public@gitlab.com"}
	inc, _, _ := commitOwnershipOutcome(c, id, aliasEmailSet(nil))
	if !inc {
		t.Fatal("expected committer match on public_email")
	}
}

func TestCommitOwnershipOutcome_alias(t *testing.T) {
	t.Parallel()
	u := source.GitLabCurrentUser{ID: 1, Email: "me@home.com"}
	id := identityEmailSet(u)
	al := aliasEmailSet([]string{" WORK@CORP.IO "})
	c := source.NormalizedCommit{AuthorEmail: "work@corp.io"}
	inc, _, _ := commitOwnershipOutcome(c, id, al)
	if !inc {
		t.Fatal("expected alias match")
	}
}

func TestCommitOwnershipOutcome_otherEmailExcluded(t *testing.T) {
	t.Parallel()
	u := source.GitLabCurrentUser{ID: 1, Email: "me@a.com"}
	id := identityEmailSet(u)
	al := aliasEmailSet(nil)
	c := source.NormalizedCommit{AuthorEmail: "other@b.com", CommitterEmail: ""}
	inc, notMine, unk := commitOwnershipOutcome(c, id, al)
	if inc || unk || !notMine {
		t.Fatalf("want notMine; got inc=%v notMine=%v unk=%v", inc, notMine, unk)
	}
}

func TestCommitOwnershipOutcome_unknownNoEmail(t *testing.T) {
	t.Parallel()
	u := source.GitLabCurrentUser{ID: 1, Email: "me@a.com"}
	id := identityEmailSet(u)
	c := source.NormalizedCommit{AuthorEmail: "", CommitterEmail: ""}
	inc, notMine, unk := commitOwnershipOutcome(c, id, aliasEmailSet(nil))
	if inc || notMine || !unk {
		t.Fatalf("want unknown; got inc=%v notMine=%v unk=%v", inc, notMine, unk)
	}
}

func TestMROwned(t *testing.T) {
	t.Parallel()
	if !mrOwned(mrResp{Author: authorRef{ID: 7}}, 7) {
		t.Fatal("expected owned")
	}
	if mrOwned(mrResp{Author: authorRef{ID: 8}}, 7) {
		t.Fatal("expected not owned")
	}
	if mrOwned(mrResp{Author: authorRef{ID: 0}}, 7) {
		t.Fatal("missing author should not count as owned")
	}
}

func TestOwnershipDetailsParagraph(t *testing.T) {
	t.Parallel()
	d := &source.GitLabOwnershipDiagnostics{
		FetchedCommits:  71,
		IncludedCommits: 18,
		FetchedRepos:    5,
		IncludedRepos:   2,
	}
	s := OwnershipDetailsParagraph(d)
	if s == "" || !strings.Contains(s, "71") || !strings.Contains(s, "18") {
		t.Fatalf("unexpected paragraph: %q", s)
	}
}

func TestIssueOwned(t *testing.T) {
	t.Parallel()
	if !issueOwned(issueResp{Author: authorRef{ID: 2}}, 2) {
		t.Fatal("expected owned")
	}
	if issueOwned(issueResp{Author: authorRef{ID: 3}}, 2) {
		t.Fatal("expected not owned")
	}
}
