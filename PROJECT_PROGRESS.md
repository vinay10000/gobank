# GoBank — Project Progress

## Current
- Stage: 1 — Modular Monolith
- Feature: HTTP server + health endpoint (Task 2)
- Next: configuration (port from env var)

## Completed
- [x] Task 1: Go module + `cmd/api` entrypoint, `.gitignore`, first commit

## Architectural decisions
- Module path: github.com/vinay10000/gobank
- Layout: `cmd/<binary>` for executables, `internal/` for app code, organized by domain not layer
- `.claude/` is git-ignored (local tooling only)

## In review
- Task 2: health endpoint works (GET /health → 200 JSON); fix-ups pending (`err` naming, `log.Fatal`, named handler)

## Go concepts learned
- Modules, packages, `package main`, go run / build, go fmt, go vet
- net/http: handler, ResponseWriter, Request, ServeMux, method routing ("GET /health"), ListenAndServe blocks
- Errors: functions return `error`, check `if err != nil`; don't shadow built-in names

## Technologies introduced
- Go 1.27, Git

## Bugs encountered
- `package api` in cmd/api → "is not a main package"
- `fmt.Print` has no newline → used `fmt.Println`
- Port 8080 already in use → second server fails to bind (expected)

## To revisit
- Blocking calls (why code after ListenAndServe doesn't run)
