# Changelog

All notable changes to Katha will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [0.3.0] - 2026-05-31
### Changed
- **Backend rewritten on the JVM:** the Go + Wails 2 backend was replaced with **Spring Boot 4.0.6 on Java 25**, serving a REST + SSE API and the bundled UI at `http://localhost:8765`. The existing `katha.db` and `settings.json` remain compatible.
- **Local AI via Spring AI:** all Ollama access now goes through Spring AI's `OllamaChatModel` / `OllamaApi` (default model `qwen3:8b`), reproducing the prior structured-output + `think` fallback (schema/json × think-off/on) and per-stage tuning rather than a hand-rolled HTTP client.
- **Frontend retained, rewired:** the React app is kept; Wails IPC bindings were swapped for an HTTP/SSE client (`src/lib/api.ts`) and an event shim (`src/lib/events.ts`). Generation and setup progress stream over SSE.
- **One-command build/run:** `./mvnw clean spring-boot:run` now builds the React app (via `frontend-maven-plugin`, pinned Node) and serves it; a Maven wrapper is included. Skip the frontend with `-Dfrontend.skip=true`.
### Added
- **GraalVM native image** support (`./mvnw -Pnative native:compile`) with reflection/resource hints for the Jackson DTOs and bundled SPA.
- Ported the full chapter pipeline: material builder, verbatim prompts/schemas, JSON extraction + structural repair, **title/closing-line validators with targeted LLM repair**, the **Year Brief** (YTD) compression, GitHub + GitLab source clients (incl. the GitLab **Events API** path), SQLite persistence, settings store, and macOS Keychain credentials.
### Removed
- The Go/Wails codebase (`main.go`, `internal/`, `go.mod`/`go.sum`, `wails.json`, Wails scripts and CI workflow).

## [0.2.4] - 2026-05-07
### Changed
- **Dev mocks:** When `KATHA_DEV_MOCKS` is enabled, a non-empty `mockTheme` passed into generation is forwarded to the mock activity provider (themes unchanged when unset or empty).
### Removed
- **Internal:** Unused legacy GitHub `ActivityProvider` wrapper (`internal/activity/github`) and dead `App` provider fields that were never read. GitHub and GitLab generation still use the unified `internal/source` providers.
- **Pipeline:** `PolishYTDAfterContentRepair` no-op hook and its call sites; behavior matches the previous always-`nil` path.

## [0.2.3] - 2026-05-06
### Changed
- **Backend structure:** Refactored the Go backend to be more idiomatic and maintainable.
- **JSON handling:** Isolated model JSON extraction, parsing, and repair logic into a dedicated `internal/generation/modeljson` package to improve modularity and break import cycles.
- **Internal cleanup:** Consolidated interfaces, removed redundant filename prefixes, and grouped quality validation and repair logic together.

## [0.2.2] - 2026-05-06
### Changed
- **Chapter voice (full send):** prompts push a harsher, maximally “unhinged” dev-journal bite—melodrama and venom aimed at merges, repos, tooling, and the week’s slips, with bleak self-own allowed only when evidenced in the activity. Stronger profanity when it earns a line; prompts only (same JSON schema).
- **Repair prompts:** closing-line and title repairs match the sharper voice instead of drifting toward neutral copy.
- Grounding and safety: still only real activity (repos/commits/PRs/issues/dates); no invented incidents. Hard rails retained in prompts (no slurs, hate toward groups, gratuitous coworker pile-ons, or sexual degradation).

## [0.2.1] - 2026-05-06
### Changed
- **Chapter voice:** generation uses a single “unhinged dev journal” style—funnier, sharper, slightly chaotic narration while staying strictly anchored to repos, commits, PRs, issues, and dates in the activity input (no invented drama or outcomes). Implemented via prompt wording only; same JSON chapter schema and parsing as before.
- **Repair prompts:** title and closing-line (`Line to Keep`) repairs follow the same voice so fixes do not snap back to flat corporate prose.
### Added
- **Voice guardrails:** anti-chaos-crutch wording, variety hints for openings and metaphors, and sparse optional mild profanity when it improves tone (work-directed only; no slurs or insults aimed at people).

## [0.2.0] - 2026-05-03
### Added
- **Year-to-date:** activity compressed into a Year Brief before generation; JSON repair and diagnostics when checks fail.
- **Diagnostics:** overlap metrics for range/material and similarity warnings when overlap with recent chapters relaxes similarity checks.
- **Dedup:** recent persisted chapters feed range/fragment overlap for the chapter being generated.
### Changed
- **Validation:** strong overlap with recent work downgrades some checks to warnings (title similarity, duplicate closings, thread vs archive); strict when overlap is low.
- **Carry-forward:** repair can clear vague `whatToContinue`; reader and export omit that section when empty.
- **YTD body:** allows 2–3 paragraphs (relaxed counts).
- **Reader:** carry-forward and “Line to keep” titles/layout.
- **Internal:** `internal/` split into `ollama` / `homebrew` packages; dead code removed; pointer receivers on `OllamaJournalGenerator`; tests colocated.
### Fixed
- YTD carry-forward parsing and repair fallbacks.
- Setup screen when source verification fails.
- `GetSetupStatus` skips redundant Ollama checks.
- Onboarding source-connection messaging.

## [0.1.6] - 2026-05-01
### Added
- **GitLab (personal journal):** activity is limited to work **authored as the signed-in user**—commits matched by account / public / **additional commit emails** (multiline setup field), merge requests and issues by **author id**, and project/user events by **`author_id`**. Teammate activity is not sent to the model.
- **GitLab:** identity diagnostics (**fetched vs included** counts for commits, MRs, issues, repos) appended to activity **details** for transparency; clear in-app message when activity exists but **none** matches your identity (**`NO_GITLAB_OWNED_ACTIVITY`**).
### Changed
- **GitLab:** repo inventory, counts, and generation input are built **only** from included (identity-matched) activity. This supersedes the broader project-wide inclusion described in **0.1.5** for MRs, issues, and unscoped commits.

## [0.1.5] - 2026-05-01
### Fixed
- **GitLab activity:** generation no longer comes back empty for healthy projects. Commits are no longer filtered by profile email vs commit author (noreply / alternate emails). Merge requests and issues use project-wide listing with in-range filtering instead of **`created_by_me`** only.
### Added
- **GitLab:** per-project **Events** API and optional user **`/events`** (with deduplication), commit fallback when filtered project events are empty, structured **`EMPTY_ACTIVITY_RESPONSE`** / fetch logs (token-free URLs), and clearer empty-state copy when no activity is found.
### Changed
- **GitLab:** MR/issue fetch defaults (**`state=all`**, **`order_by=updated_at`**, **`sort=desc`**, **`per_page=50`**); commits try an unbounded recent fetch first, then **`since`/`until`** if needed.

## [0.1.4] - 2026-05-01
### Fixed
- **Local AI (macOS release builds):** find the **`ollama` CLI** the same way as Homebrew install when the app’s **PATH is minimal** (Finder-launched apps). Katha now checks next to the resolved **`brew`** binary and standard **`/opt/homebrew/bin`** / **`/usr/local/bin`** locations, then runs **`serve`** and **`pull`** with that **absolute path**—fixing setup failures after `brew install ollama` where the UI reported it could not reach `127.0.0.1:11434` even though Ollama was installed.
### Removed
- **Local setup:** Advanced Ollama API URL panel and in-app host override UI (endpoint checks use the default / environment as before).

## [0.1.3] - 2026-05-01
### Added
- **Local AI:** when a probe finds Ollama **installed but not running** on the default endpoint, Katha **starts it automatically** (`ollama serve` when the CLI is on `PATH`; on macOS, **`open -a Ollama`** when the app is present), then **re-probes** so the UI reflects readiness without an extra manual step.
### Changed
- **Local AI setup (UI):** compact, left-aligned setup panel again (no large centered hero); calmer, story-aligned copy with less repetition of “writer”; friendlier primary actions (“Set up local writing”, “Start local setup”, “Download language pack”, etc.); setup journey sidebar label **Local setup** instead of “Local AI”.
- **Local AI setup (download / load / test):** progress bar stays primary; **“What Katha is doing”** task list with subtle completed / active / pending states; **Check again** and extra footer noise hidden during that phase; short privacy lines with more breathing room above them.
- **Setup errors & generation failures:** technical `details` text is **shown inline** when present—no separate **Show details** / **Hide details** toggle.
### Removed
- **Local AI setup:** collapsible **Show details** diagnostics block (API/CLI/model grid). Error copy no longer points users at that control.

## [0.1.2] - 2026-05-01
### Fixed
- **Frontend build:** type the `GetAppVersion` `.then` callback parameter as `unknown` so strict TypeScript (`noImplicitAny`) passes during `tsc` / IDE checks.

## [0.1.1] - 2026-05-01
### Fixed
- **Local AI setup (macOS):** resolve **Homebrew** when the GUI app has a minimal `PATH` (no shell profile). Katha now checks the default install locations (`/opt/homebrew/bin/brew`, `/usr/local/bin/brew`), runs `brew install ollama` with the resolved **absolute** path, injects a stable subprocess `PATH` for the install command, logs resolution and brew output for debugging, and shows clearer copy when Homebrew is present but not on the app `PATH`.

## [0.1.0] - 2026-05-01
### Added
- **Activity sources:** connect **GitHub** and **GitLab** (tokens and scope) to pull commits, pull requests, issues, and related signals.
- **Time ranges:** generate a Katha for a **week**, **month**, **year**, or a **custom** date range.
- **Local AI:** guided **Ollama** setup (install, model, smoke test) and story generation without sending code to the cloud by default.
- **Chapters:** persist generated Kathas, browse **recent chapters**, reopen and read past narratives.
- **Narrative structure:** each Katha aims to include summary, key moments, challenges, learnings, and where the work is heading—presented in a calm reading UI (timeline, raw view, focus mode).
- **macOS distribution:** native Wails app with version shown in the header; **GitHub Actions** builds and attaches **`Katha-macos-v*`** zips when a **GitHub Release** is published (unsigned; Gatekeeper may prompt on first open).

[Unreleased]: https://github.com/acltabontabon/Katha/compare/v0.2.4...HEAD
[0.2.4]: https://github.com/acltabontabon/Katha/releases/tag/v0.2.4
[0.2.3]: https://github.com/acltabontabon/Katha/releases/tag/v0.2.3
[0.2.2]: https://github.com/acltabontabon/Katha/releases/tag/v0.2.2
[0.2.1]: https://github.com/acltabontabon/Katha/releases/tag/v0.2.1
[0.2.0]: https://github.com/acltabontabon/Katha/releases/tag/v0.2.0
[0.1.6]: https://github.com/acltabontabon/Katha/releases/tag/v0.1.6
[0.1.5]: https://github.com/acltabontabon/Katha/releases/tag/v0.1.5
[0.1.4]: https://github.com/acltabontabon/Katha/releases/tag/v0.1.4
[0.1.3]: https://github.com/acltabontabon/Katha/releases/tag/v0.1.3
[0.1.2]: https://github.com/acltabontabon/Katha/releases/tag/v0.1.2
[0.1.1]: https://github.com/acltabontabon/Katha/releases/tag/v0.1.1
[0.1.0]: https://github.com/acltabontabon/Katha/releases/tag/v0.1.0
