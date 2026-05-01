# Katha

**Katha = your work, told as a story.**

## Overview

Katha is a macOS-native app that turns raw developer activity into something readable: a narrative of your work across time.

It takes fragmented signals like commits, pull requests, and issues, then shapes them into a journal you can actually reflect on. Not just what changed, but what happened.

Katha sits between technical activity and human understanding. It helps you see the arc of your work, week by week, month by month, year by year.

## The Problem

Most engineering work is recorded in fragments.

- Commits are atomic and often contextless.
- Pull requests show decisions, but not the full journey.
- Issues capture tasks, not meaning.
- Performance reviews rely too much on memory.
- Activity feeds are noisy and hard to interpret.

On their own, these signals are useful for systems. Not always for people.

## The Idea

Your work already has a story.

It is just hidden in your development activity.

Katha reveals that story by gathering the fragments and turning them into a coherent narrative you can revisit, learn from, and use when it matters.

## How It Works

- Pulls activity from GitHub and GitLab.
- Processes and groups work by timeframe.
- Uses local AI (Ollama) to generate a narrative.
- Produces a weekly, monthly, or yearly Katha.

## What is a "Katha"?

A Katha is a generated narrative of your work over a given period.

Each Katha is structured to be useful and reflective, typically including:

- **Summary**: what this period was about.
- **Key moments**: important shifts, decisions, or outcomes.
- **Challenges**: where things were messy, blocked, or uncertain.
- **Learnings**: what changed in your thinking or approach.
- **Next chapter**: where the work appears to be heading.

## Philosophy

Katha is built on a simple belief: work is more than commits.

- Reflection matters, especially in technical work.
- Narrative creates meaning from scattered effort.
- Understanding your work is different from tracking your output.
- This is not a productivity scoreboard.
- This is a storytelling layer for your engineering life.

## Tech Stack

- Go
- Wails
- React
- Tailwind CSS
- Framer Motion
- Ollama (local AI)

### macOS builds

GitHub Actions builds Katha for macOS on every push to `main`, on pull requests, and on demand ([workflow_dispatch](https://docs.github.com/en/actions/using-workflows/manually-running-a-workflow)).

- **Development builds:** open the latest [Build macOS](https://github.com/acltabontabon/Katha/actions/workflows/build-macos.yml) workflow run and download the **Katha-macos** artifact (`Katha-macos.zip`).
- **Tagged releases:** push a tag matching `v*` (for example `v0.1.0`). The workflow attaches `Katha-macos.zip` to a [GitHub Release](https://github.com/acltabontabon/Katha/releases) for that tag.

These CI builds are **unsigned**. macOS may show a Gatekeeper warning; you can open the app via **right-click → Open** the first time. Code signing and notarization are planned for smoother distribution later.

Tagged workflow runs upload **`Katha-macos-vX.Y.Z.zip`** (for example `Katha-macos-v0.1.0.zip`). Other runs use **`Katha-macos.zip`**.

### Versioning and changelog

Katha follows [Semantic Versioning](https://semver.org/). The canonical app version lives in the **`VERSION`** file at the repository root (for example `0.1.0`). Git tags use a **`v`** prefix (for example `v0.1.0`).

- **`wails.json`** `info.productVersion` and **`frontend/package.json`** `version` should match **`VERSION`** when you cut a release.
- Human-facing release notes live in **`CHANGELOG.md`** ([Keep a Changelog](https://keepachangelog.com/) style). GitHub Releases also get auto-generated notes from merged changes.

**Cutting a release:** update `VERSION`, `CHANGELOG.md`, `wails.json` → `info.productVersion`, and `frontend/package.json` → `version`; run `npm install` in `frontend` so `package-lock.json` stays in sync; commit; then create and push tag `vX.Y.Z`. CI checks that the tag matches `VERSION` before publishing the release asset.

## Status

Early stage. Built for personal use first.

## Future Direction

- Better storytelling quality and consistency.
- Smarter activity grouping and aggregation.
- Richer, calmer reading experience in the UI.
