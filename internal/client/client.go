package client

import (
	"context"
	"fmt"
	"os"

	"github.com/shurcooL/githubv4"
	"golang.org/x/oauth2"
)

// Config holds the repository target for queries.
type Config struct {
	Owner string
	Name  string
}

// ConfigFromEnv reads REPO_OWNER and REPO_NAME from environment variables.
func ConfigFromEnv() Config {
	owner := os.Getenv("REPO_OWNER")
	name := os.Getenv("REPO_NAME")
	if owner == "" || name == "" {
		fmt.Fprintln(os.Stderr, "REPO_OWNER and REPO_NAME environment variables are required")
		os.Exit(1)
	}
	return Config{Owner: owner, Name: name}
}

// New creates a githubv4 client authenticated via GITHUB_TOKEN env var.
func New() *githubv4.Client {
	token := os.Getenv("GITHUB_TOKEN")
	if token == "" {
		fmt.Fprintln(os.Stderr, "GITHUB_TOKEN environment variable is required")
		os.Exit(1)
	}
	src := oauth2.StaticTokenSource(&oauth2.Token{AccessToken: token})
	httpClient := oauth2.NewClient(context.Background(), src)
	return githubv4.NewClient(httpClient)
}

// PrintBranches prints a numbered list of branch names.
func PrintBranches(branches []string) {
	for i, b := range branches {
		fmt.Printf("  %3d. %s\n", i+1, b)
	}
}
