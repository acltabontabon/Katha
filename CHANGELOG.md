# Changelog

All notable changes to Katha will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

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

[Unreleased]: https://github.com/acltabontabon/Katha/compare/v0.1.2...HEAD
[0.1.2]: https://github.com/acltabontabon/Katha/releases/tag/v0.1.2
[0.1.1]: https://github.com/acltabontabon/Katha/releases/tag/v0.1.1
[0.1.0]: https://github.com/acltabontabon/Katha/releases/tag/v0.1.0
