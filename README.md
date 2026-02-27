# GitHub GraphQL Branch Listing Examples

Demonstrates how `orderBy` and `direction` affect branch listing via the GitHub GraphQL API's `refs` query, targeting `helmfile/helmfile`.

## Setup

```
export GITHUB_TOKEN=<your token>
```

## Make Targets

| Target | What it does |
|---|---|
| `make all` | Runs all examples below in sequence. |
| `make no-orderby` | Lists branches without `orderBy`. GitHub returns them in alphabetical order. |
| `make orderby-desc` | Lists branches with `orderBy: {field: TAG_COMMIT_DATE, direction: DESC}`. Most recently committed branches appear first. |
| `make orderby-asc` | Lists branches with `orderBy: {field: TAG_COMMIT_DATE, direction: ASC}`. Oldest branches appear first. |
| `make orderby-no-direction` | Lists branches with `orderBy: {field: TAG_COMMIT_DATE}` but omits `direction`. Fails because GitHub requires `direction` in `RefOrder`. |
