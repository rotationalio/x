# Project Overview & Stack
- A library of packages and modules that provide common functionality across all of our projects.
- Each package and module is stored in its own folder with its on README.md, and is listed in the top level README.md
- These packages must be dependency free, with the exception of golang.org/x subpackages, do not add a new dependency to go.mod.
- Language: Go 1.27+ (see `go.mod` for the exact version; CI uses the same version via `go-version-file`)


# Commands
- Test all: `go test -race ./...`
- Lint & format: `staticcheck ./...` and `gofmt -s -w .`
- Build: `go build ./cmd/...`
- Tidy modules: `go mod tidy`
- Vulnerability scan: `go run golang.org/x/vuln/cmd/govulncheck@latest ./...`
- Lint workflows: `actionlint .github/workflows/*.yaml`
- CI is defined in `.github/workflows` (`tests.yaml` runs lint, tests, and build; `container.yaml` builds the Docker image).

# Go Conventions
- Dependency free code, only rely on the standard library.
- Where possible use generics to implement library code.
- Always pass `context.Context` as the first parameter in I/O or network functions.
- Use `any` instead of `interface{}`.
- Do not use `errors.New` inside of functions, instead define errors as variables in an `errors.go` file and return the variable.


# Testing Rules
- Co-locate unit tests (`*_test.go`) next to implementation files.
- Prefer table-driven tests using `t.Run` subtests (`s.Run` inside testify suites so that the suite hooks run).
- Add a regression test for every bug fix when practical.
- Use go.rtnl.ai/x/assert for assertion statements in tests
- Every require assertion must have a message explaining why the assertion is needed or what the assertion is testing for.

# PR Instructions
- If working on a Shortcut story, make sure the branch is `sc-XXXX/feature` where XXXX is the story number and feature is a slugified short description of the feature.
- If working on a Shortcut story, make sure `FIXES SC-XXXX` is in the body of the git commit message.
- When working on a story, make sure it is added to the current sprint and assigned an owner if it doesn't have one, and move it to the "Working on it" column in Shortcut. Ensure all stories being worked on have an effort estimate of 1, 2, 3, 5, 8, or 13 points.
- Use conventional commits to describe the type of change, prefix the PR title with [FEAT] for features or [FIX] for bug fixes. You can also use the [CHORE], [DOCS], [STYLE], [REFACTOR], [PERF], and [TEST] prefixes where appropriate.
- Always run `staticcheck ./...` and `go test -race ./...` before committing.
- Never commit secrets such as `.env` files or local `*.db` databases.
- Update this file when project conventions change.
