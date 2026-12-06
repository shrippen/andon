package sources_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"andon/internal/sources"
)

// TestGitHubForeignPRs: with an owner, PRs by others in the owner's
// repos are searched; without one, none.
func TestGitHubForeignPRs(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/search/issues" || r.URL.Query().Get("q") != "is:open is:pr -author:@me user:alex" {
			w.Write([]byte(`[]`))
			return
		}
		w.Write([]byte(`{"items":[{"title":"Add docs","number":9,"pull_request":{},"user":{"login":"bob"},
			"repository_url":"https://api.github.com/repos/alex/b"}]}`))
	}))
	defer srv.Close()

	fetch := func(owner string) *sources.GitHubDataset {
		raw, err := sources.GitHubData.Fetch(context.Background(), sources.Ctx{URL: srv.URL, Secret: "t", Options: map[string]any{"owner": owner}})
		if err != nil {
			t.Fatal(err)
		}
		return raw.(*sources.GitHubDataset)
	}
	if d := fetch("alex"); len(d.Foreign) != 1 || d.Foreign[0].Author != "bob" || d.Foreign[0].Repo != "alex/b" {
		t.Fatalf("foreign: %+v", d.Foreign)
	}
	if d := fetch(""); len(d.Foreign) != 0 {
		t.Fatalf("without owner: %+v", d.Foreign)
	}
}

// TestGitHubForeignPRsPage: a PR behind a full search page is still read.
func TestGitHubForeignPRsPage(t *testing.T) {
	item := func(n int, author string) string {
		return `{"number":` + strconv.Itoa(n) + `,"pull_request":{},"user":{"login":"` + author + `"},"repository_url":"https://api.github.com/repos/alex/b"}`
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/search/issues" || !strings.Contains(r.URL.Query().Get("q"), "user:alex") {
			w.Write([]byte(`[]`))
			return
		}
		if r.URL.Query().Get("page") == "2" {
			w.Write([]byte(`{"items":[` + item(1, "bob") + `]}`))
			return
		}
		var list []string
		for n := range 100 {
			list = append(list, item(100+n, "dependabot[bot]"))
		}
		w.Write([]byte(`{"items":[` + strings.Join(list, ",") + `]}`))
	}))
	defer srv.Close()

	raw, err := sources.GitHubData.Fetch(context.Background(), sources.Ctx{URL: srv.URL, Secret: "t", Options: map[string]any{"owner": "alex"}})
	if err != nil {
		t.Fatal(err)
	}
	foreign := raw.(*sources.GitHubDataset).Foreign
	if len(foreign) != 101 || foreign[100].Author != "bob" {
		t.Fatalf("foreign: %d", len(foreign))
	}
}
