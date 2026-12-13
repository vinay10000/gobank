# GoBank — Project Progress

## Current
- Stage: 1 — Modular Monolith
- Feature: Structured logging — switch to `log/slog` JSON logger (Task 6)
- Next: PostgreSQL (Docker intro, first table, connecting from Go)

## Completed
- [x] Task 1: Go module + `cmd/api` entrypoint, `.gitignore`, first commit
- [x] Task 2: HTTP server + `GET /health` (net/http ServeMux, log.Fatal on startup failure)
- [x] Task 3: `healthResponse` struct + `writeJSON(w, status, data) error` helper (closed at user request; Q1 answer given in note)
- [x] Task 4: `TestHealthHandler` in `cmd/api/main_test.go` (httptest recorder, Errorf vs Fatalf, decode with `&`) — passes
- [x] Task 5: `getEnv(key, fallback)` + port from `PORT`, startup log before blocking call, `TestGetEnv` covering both paths (t.Setenv)

## Architectural decisions
- Module path: github.com/vinay10000/gobank
- Layout: `cmd/<binary>` for executables, `internal/` for app code, organized by domain not layer
- `.claude/` is git-ignored (local tooling only)
- Router: stdlib `http.ServeMux` (Go 1.22+ method patterns) — no Chi for now

## Go concepts learned
- Modules, packages, `package main`, go run / build, go fmt, go vet
- net/http: handler, ResponseWriter, Request, ServeMux, method routing ("GET /health"), ListenAndServe blocks
- Errors: functions return `error`, check `if err != nil`; don't shadow built-in names
- Structs, struct tags, `encoding/json` (Encoder), `any`, helper functions returning `error`
- `log.Fatal` only at startup in `main`; `log.Println` inside handlers
- `go fmt`, `go vet` (caught unexported field with json tag)

- Git: staging area (`git add`) vs commit

## Technologies introduced
- Go 1.27, Git

## Bugs encountered
- `package api` in cmd/api → "is not a main package"
- `fmt.Print` has no newline → used `fmt.Println`
- Port 8080 already in use → second server fails to bind (expected)
- Variable named `error` shadowed the built-in type → renamed to `err`
- Second `ListenAndServe(":8080", nil)` call → would start a server with no routes; removed
- `git commit` without `git add` → nothing staged
- Task 3 review 1: `writeJSON` missing `return` (compile error), ignored `status` param (hard-coded 200), handler not yet switched to helper
- Task 3 review 2: `writeJSON()` called with no arguments; `log.Fatal` used inside handler (would kill server)
- Task 3 review 3: mixed up HTTP status code with JSON `status` field (made it `int` 200); passed `hr.Service` instead of whole struct → body was `"GoBank"`
- Task 3 review 4: code correct; still pending `go fmt`, "gobank" casing, check-question answers
- Task 3 review 5: code ✅ final. Q1 (exported fields & JSON) unanswered → reteach via experiment; Q2 misconception: thought `log.Println` shows error to the user (it goes to server log only)
- Task 3 review 6: experiment 1 done (saw field vanish + go vet warning); Q1 still describes *what*, not *why*; experiment left in main.go (needs undo); experiment 2 pending
- Task 4 review 1: `rec.Header().Get("application/json")` → passed header value instead of name; test failed (bug in test, not handler)
- Task 5 review 1: startup log placed after blocking `ListenAndServe` (never prints); `TestGetEnv` had no assertions (can't fail) and case 2 duplicated case 1; files not gofmt'd
- Task 5 review 2: log order fixed ✅; `t.Errorf` called without `if` → test always fails; case 2 still sets "9090"
- Task 5 review 3: assertions correct ✅; case 2 sets PORT to a value, so the fallback path is never tested; gofmt still not run

## To revisit
- Blocking calls (why code after ListenAndServe doesn't run)
- Exported (capitalized) fields and why `encoding/json` can't see lowercase ones
- Logs are server-side only (never shown to users; never log secrets)
- `t.Fatalf` vs `t.Errorf` (answered "idk"); why `&` in Decode (half answer)
- Handler tests skip the router (thought they'd catch a route typo)
