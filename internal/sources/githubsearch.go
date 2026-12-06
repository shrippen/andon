package sources

import (
	"context"
	"net/url"
	"strconv"
	"strings"

	"andon/internal/drivers/services"
)

// githubSearch lists open issues or PRs for a search query, page by
// page (at most githubPages), so many bot PRs do not push others off
// the first; best effort, a failed page ends the list there.
func githubSearch(ctx context.Context, api services.KeyedApi, query string) []Issue {
	var out []Issue
	for page := 1; page <= githubPages; page++ {
		raw, err := api.Get(ctx, "search/issues", url.Values{"q": {query}, "per_page": {githubPerPage}, "page": {strconv.Itoa(page)}})
		if err != nil {
			return out
		}

		items := asList(asMap(raw)["items"])
		for _, item := range items {
			m := asMap(item)
			out = append(out, Issue{
				Repo:  strings.TrimPrefix(asStr(m["repository_url"]), githubRepoPrefix),
				Title: asStr(m["title"]), URL: asStr(m["html_url"]), Number: asInt64(m["number"]),
				Pull: m["pull_request"] != nil, Updated: parseTime(m["updated_at"]), Author: asStr(asMap(m["user"])["login"]),
			})
		}
		if len(items) < githubPageSize {
			return out
		}
	}
	return out
}

// githubRepoPrefix precedes "owner/name" in a search item's repository_url.
const githubRepoPrefix = "https://api.github.com/repos/"
