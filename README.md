# GitHub Skill Lab — Go Edition

This repo is a hands-on lab generated via ChatGPT to learn GitHub (web/iOS first), then safe CLI via **Codespaces**, and DevOps basics with CI/CD.

## What you’ll practice
- Issues/PRs/labels with clean workflows
- Go builds & tests in GitHub Actions
- Security: Dependabot, CodeQL, govulncheck
- SBOM generation
- Triggering CI from ChatGPT using `workflow_dispatch`

## Quick start
1. Open in **Codespaces**.
2. Run tests: `go test ./...`
3. Make a change in `lab/go-sample/hello.go`, push a branch, open a PR.
4. Watch **Actions** → `CI (Go)` job.
5. Try **Actions → ChatGPT Dispatch** and choose `task=test` or `build`.

## Structure
- `.github/workflows/ci.yml` — build & test with cache
- `.github/workflows/codeql.yml` — static analysis
- `.github/workflows/govulncheck.yml` — Go vuln scanner
- `.github/workflows/sbom.yml` — generate CycloneDX SBOM
- `.github/workflows/chatgpt_dispatch.yml` — manual/API-triggered tasks
- `.github/dependabot.yml` — automated updates
- `.devcontainer/` — Codespaces with Go + gh CLI
- `lab/go-sample/` — tiny Go module with tests
