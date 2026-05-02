# Changelog

All notable changes to Katha will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Added
- **Year-to-date writing:** activity is compressed into a deterministic **Year Brief** (themes, projects, caps) before a single local generation call; one structural **JSON repair** pass on malformed model output; failure cards can show **compressed theme count**, **final prompt material count**, JSON repair flags, and **content repair** diagnostics (**fields touched**, validation reasons **before** and **after** targeted repairs). Katha does **not** synthesize a placeholder chapter when checks still fail.

### Changed
- **Year-to-date chapter body:** validation treats the body as one unit (**2–3** paragraphs, **4–9** sentences total, **≤5** sentences per paragraph, **1-sentence** opening or closing allowed) instead of requiring **2–4** sentences in every paragraph; **chapter, monthly arc, and field note** body rules are unchanged. Body repair for YTD follows the same shape and includes **material anchors**.
- **Reader:** arc / long-range post-memory section title is **Carry it forward** (was **Use this later**), including markdown export; **Line to keep** (optional closing line) sits **inside** the same card as takeaway / memory / carry-forward when both are present, with a light in-card divider; removed the extra **A phrase worth carrying** line under Line to keep.

### Fixed
- **Year-to-date:** carry-forward parsing and repair are aligned with the YTD JSON shape (no hard reject on mixed-mode carry-forward objects); optional **closing line** falls back to empty after a failed targeted repair instead of failing the whole chapter when rules still fail.

### Changed (internal)
- **Go layout:** split large `app.go` / `generator_ollama.go` / `bootstrap/ollama.go` into smaller same-package files for readability; shared multiline parsing in `internal/source`; GitLab UI host string via `gitlab.DisplayHost`. No intentional API or behavior change. Follow-ups: further split `generator_ollama.go` (still large), optional GitHub client layering cleanup.
- **`go vet`:** `OllamaJournalGenerator` now uses pointer receivers (fixes copy-lock warnings); `NewOllamaJournalGenerator` returns `*OllamaJournalGenerator`.
- **Dead code:** removed unused Wails-bound methods (`History`, skip/setup helpers, host/source toggles), unused `domain.ModelProvider`, unused `GitHubTokenStore` type alias, duplicate `LocalWriterStatusDTO` / internal probe JSON-alias fields, orphan setup components (`ReadyState`, `SetupStep`), empty `katha-releases/` dir; replaced `maxInt` with built-in `max`.
- **Tests:** root `package main` tests colocated as `app_chapters_test.go` and `app_dto_map_test.go` (replacing `app_test.go` / `app_ollama_copy_test.go`); behavior unchanged.

### Fixed
- **Setup:** failed GitHub/GitLab verify no longer closes the setup screen if onboarding was already complete.
### Changed
- **`GetSetupStatus`:** skips Ollama generate; uses reachability + saved “last good” test when the model still matches.
- **Setup:** no GitHub/GitLab → setup on launch; **Back to Katha** ignored until a source is connected.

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

[Unreleased]: https://github.com/acltabontabon/Katha/compare/v0.1.6...HEAD
[0.1.6]: https://github.com/acltabontabon/Katha/releases/tag/v0.1.6
[0.1.5]: https://github.com/acltabontabon/Katha/releases/tag/v0.1.5
[0.1.4]: https://github.com/acltabontabon/Katha/releases/tag/v0.1.4
[0.1.3]: https://github.com/acltabontabon/Katha/releases/tag/v0.1.3
[0.1.2]: https://github.com/acltabontabon/Katha/releases/tag/v0.1.2
[0.1.1]: https://github.com/acltabontabon/Katha/releases/tag/v0.1.1
[0.1.0]: https://github.com/acltabontabon/Katha/releases/tag/v0.1.0
