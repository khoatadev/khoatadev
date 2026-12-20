# AGENTS.md — khoatadev GitHub Profile README

## Project Context
- **Summary**: Mono "spec sheet" GitHub Profile README for `khoatadev` (near-black/off-white palette, single signal-orange accent, square corners, light-mode aware) powered by a zero-dependency Go stdlib SVG/Markdown generator and daily GitHub Actions automation (live GraphQL stats + custom activity heatmap).
- **Source of Truth**:
  - Product & technical specification: `SPEC.md`
  - Sequential implementation plan: `TASKS.md`

## Tech Stack & Commands
- **Stack**: Go (`go 1.24` in `go.mod`, stdlib-only), GitHub Actions (`actions/checkout`, `actions/setup-go`).
- **Install**: `N/A` (zero external Go dependencies).
- **Dev (offline)**: `go run ./cmd/gen-profile --offline`
- **Dev (online)**: `GITHUB_TOKEN="$(gh auth token)" go run ./cmd/gen-profile`
- **Build**: `go build ./...`
- **Typecheck**: `go vet ./...`
- **Lint / Format**: `test -z "$(gofmt -l .)"`
- **Test**: `go test -race ./...`
- **Full Verify Suite**: `test -z "$(gofmt -l .)" && go vet ./... && go test -race ./... && go build ./...`

## Structure & Coding Conventions
- **Key directories**:
  - `cmd/gen-profile/`: CLI entrypoint, flags (`--config`, `--out-dir`, `--offline`), wiring, exit codes.
  - `internal/config/`: `profile.config.json` loading and validation.
  - `internal/github/`: GitHub GraphQL client, `PROFILE_TOKEN` -> `GITHUB_TOKEN` fallback, streak, language and daily contribution (`Days`) aggregation.
  - `internal/render/`: Self-contained mono spec-sheet SVG renderers (`header.svg`, `sheet.svg`, `activity.svg`), shared theme (palette tokens, light-mode `<style>`, panel frame, text/bar helpers, XML helpers), and `README.md` assembly.
  - `assets/`: Generated SVGs (`header.svg`, `sheet.svg`, `activity.svg`).
  - `.github/workflows/`: Automated daily profile update workflow (`update-profile.yml`: test guard, generator, `[skip ci]` commit).
- **Conventions**:
  - Idiomatic Go (`gofmt` clean, small focused packages, explicit error wrapping with `%w`, table-driven tests with `testing` and `net/http/httptest`).
  - Write generated files atomically (write temp file in same directory + rename) so failures never corrupt existing SVGs or `README.md`.

## Guardrails (Do / Don't)
- **Verify Before Done**: Always run relevant verification commands (build, typecheck, lint, tests) and confirm they pass before marking a task complete; never claim done without running and observing verification output.
- **Task Tracking & Spec Sync**: Update task status in `TASKS.md` (`[ ]` -> `[~]` -> `[x]`) after completing each task, and record a short note in the Deviations Log if anything meaningfully changed from `SPEC.md`.
- **Strict Scope & Dependencies**: Stay strictly within the current task's scope; do not implement out-of-scope features or add new packages/dependencies unless specified in `SPEC.md` or explicitly approved by the user.
- **Stop & Ask on Ambiguity**: If requirements are ambiguous, blocked, or conflict with `SPEC.md`, stop and ask the user instead of guessing.
- **Language Policy**: Write code, comments, identifiers, and commit messages in English; communicate and explain everything to the user in Vietnamese.
- **Commit Per Task, Never Auto-Push**: After verifying a task and updating `TASKS.md`, create a clean local Conventional Commit referencing the task ID (e.g., `feat(T01): ...`). **Never run `git push`** unless explicitly allowed by the user.
- **One Task Per Session & Scope Discipline**: Complete strictly **one task per session** (unless the user explicitly asks to continue to another task in the same session). If a task turns out significantly larger than planned or blocked by an unexpected dependency, stop and propose splitting it vertically in `TASKS.md` rather than forcing an oversized commit.
- **Token & Verification Hygiene**: Read only the task's `SPEC refs` and listed/related files instead of scanning the entire repo unnecessarily; run targeted tests while iterating, then run the full verification suite once before committing.
- **Project-Specific Rules**:
  - **Zero External Go Dependencies**: Keep `go.mod` free of third-party modules and keep the `go 1.24` directive for CI compatibility.
  - **GitHub SVG CSP & Valid XML**: Every generated SVG must be self-contained (no `<script>`, no external fonts/stylesheets/images), XML-escape all dynamic text, and validate cleanly with `encoding/xml`.
  - **Mono Spec-Sheet Design**: Palette, type scale, 840px panel width and heatmap ramp come only from `theme.go` tokens (near-black/off-white + single `#ff5f1f` accent); no glow, gradients, rounded corners, scanlines or ASCII art. Every SVG carries a `@media (prefers-color-scheme: light)` block.
  - **Privacy & Secret Hygiene**: Never log `PROFILE_TOKEN`/`GITHUB_TOKEN` and never emit private repository names or URLs into generated SVGs (the heatmap carries only date + count), `README.md`, or stdout/stderr.
  - **CI Loop Protection**: Automated commits must include `[skip ci]`, and `.github/workflows/update-profile.yml` must not trigger on pushes touching only `assets/**` or `README.md`.

## Session Execution Protocol
Follow this exact loop when implementing tasks in any session (AGY or OpenCode):
1. **Load Context**: Read `TASKS.md` first, pick the target task, then read only the `SPEC.md` sections listed in its `SPEC refs` and the files listed under `Files` (expand only as needed).
2. **Select Next Task**: Pick **one** next `[ ]` task whose `Depends on` tasks are all `[x]` (unless the user specifies another task ID).
3. **Start Task**: Mark the task `[~]` in `TASKS.md` before coding.
4. **Implement**: Build only what is required for that task, adhering to `SPEC.md` and the Guardrails above. If the task turns out significantly larger than planned or uncovers an unexpected prerequisite, stop and ask the user to split it vertically in `TASKS.md` rather than forcing an oversized diff.
5. **Verify**: Run targeted tests for this slice while iterating, then run the full `Automated Checks` (build, typecheck, lint, tests) once before marking `[x]` and confirm `User Demo / E2E Check` works.
6. **Update Tracking**: Mark the task `[x]` in `TASKS.md`. If any approved adjustment differed from `SPEC.md`, add a note under the Deviations Log in `TASKS.md`.
7. **Local Commit**: Stage the task changes (including `TASKS.md`) and create a local Conventional Commit referencing the task ID (e.g., `feat(T01): ...`). Do **not** run `git push` unless explicitly permitted by the user.
8. **Report, User Test Guide, Next-Step Prompts & Stop**: Summarize changes, automated verification results, and commit hash to the user in Vietnamese; print clear step-by-step **Hướng dẫn kiểm thử nhanh** matching the task's `User Demo / E2E Check`; **stop after this single task**; then inspect the completed task's `Review:` tag and print copyable fenced `text` blocks:
   - If `Review: Auto-Check` (and not the final task): print ONE fenced `text` block for the next eligible task: `/do-task <T_next>` (with a 1-line Vietnamese note showing `<T_next>`'s `Tier` so the user can choose OpenCode or AGY).
   - If `Review: Checkpoint`, `Review: High-Risk`, OR all tasks are now `[x]`: print TWO fenced `text` blocks:
     1. **Prompt Review (`/review-task`)**: `/review-task <Txx>` (for `High-Risk`), `/review-task Phase <N>` (for `Checkpoint`), or `/review-task --pr` (when all tasks are `[x]`) — with a 1-line Vietnamese note recommending running it on the **other** tool (AGY ↔ OpenCode) for cross-model review, and pasting any `/review-fix` block back into the coder tool if `REQUEST CHANGES`.
     2. **Prompt bước tiếp theo (`/do-task`)**: `/do-task <T_next>` (with `Tier` note), or note that all tasks are complete.
