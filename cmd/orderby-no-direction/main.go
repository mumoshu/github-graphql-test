// Example: list branches with orderBy TAG_COMMIT_DATE but NO direction.
// This demonstrates what happens when direction is omitted from the orderBy input.
// GitHub GraphQL schema requires direction in RefOrder, so this should fail.
package main

import (
	"context"
	"fmt"
	"os"

	"github.com/mumoshu/github-graphql-test/internal/client"
	"github.com/shurcooL/githubv4"
)

func main() {
	c := client.New()
	cfg := client.ConfigFromEnv()

	// orderBy with field but no direction — GitHub's RefOrder requires both fields,
	// so this query should return an error from the API.
	var query struct {
		Repository struct {
			Refs struct {
				Nodes []struct {
					Name string
				}
			} `graphql:"refs(first: 50, refPrefix: \"refs/heads/\", orderBy: {field: TAG_COMMIT_DATE})"`
		} `graphql:"repository(owner: $owner, name: $name)"`
	}

	variables := map[string]interface{}{
		"owner": githubv4.String(cfg.Owner),
		"name":  githubv4.String(cfg.Name),
	}

	if err := c.Query(context.Background(), &query, variables); err != nil {
		fmt.Fprintf(os.Stderr, "query failed: %v\n", err)
		os.Exit(1)
	}

	var branches []string
	for _, n := range query.Repository.Refs.Nodes {
		branches = append(branches, n.Name)
	}
	client.PrintBranches(branches)
}
