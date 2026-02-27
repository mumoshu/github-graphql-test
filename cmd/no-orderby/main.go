// Example: list branches WITHOUT any orderBy parameter.
// GitHub returns refs in its default order (typically alphabetical).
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

	// No orderBy — GitHub uses its default ordering for refs.
	var query struct {
		Repository struct {
			Refs struct {
				Nodes []struct {
					Name string
				}
			} `graphql:"refs(first: 50, refPrefix: \"refs/heads/\")"`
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
