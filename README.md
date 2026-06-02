![Katha](docs/resources/000_getting_started.png)

## The Idea

Your work already has a story.

It is just hidden in your development activity.

Katha reveals that story by gathering the fragments and turning them into a coherent narrative you can revisit, learn from, and use when it matters.

## What is a "Katha"?

A Katha is a generated narrative of your work over a given period.

Each Katha is structured to be useful and reflective, typically including:

- **Summary**: what this period was about.
- **Key moments**: important shifts, decisions, or outcomes.
- **Challenges**: where things were messy, blocked, or uncertain.
- **Learnings**: what changed in your thinking or approach.
- **Next chapter**: where the work appears to be heading.

![First Chapter](docs/resources/100_first_chapter.png)
![First Chapter](docs/resources/101_first_chapter.png)

## How It Works

- **Activity Fetching**: Pulls activity (commits, PRs, issues) from GitHub and GitLab.
- **Local Processing**: Processes and groups work by timeframe on your machine.
- **Local AI**: Uses local AI (Ollama) to generate narratives—your data never leaves your machine for processing.
- **Archives**: Saves your stories in a local database for future reference.

## Security & Privacy

Katha is designed to be **local-first** and **private by default**.

- **Local AI**: All narrative generation happens on your machine via [Ollama](https://ollama.com). No code or activity data is sent to external AI providers or cloud APIs.
- **Data Sovereignty**: Your generated Kathas and activity summaries are stored in a local SQLite database.
- **Credential Safety**: Personal Access Tokens (PATs) are stored in your OS keychain (macOS Keychain) or restricted-access local files.
- **Direct Integration**: Katha communicates directly with GitHub/GitLab APIs from your machine. There is no middleman server.
- **No Telemetry**: Katha does not include tracking, analytics, or "phone-home" telemetry.

For more details, see the [Privacy Policy](PRIVACY.md) and [Accessibility Statement](docs/accessibility.md).

## Tech Stack

- Go
- Wails
- React
- Tailwind CSS
- Framer Motion
- Ollama (local AI)

## Releases & Install

### Supported platforms

- **macOS (universal)** — Apple Silicon and Intel. Each release attaches a single `Katha-macos-universal-<tag>.zip` to the corresponding [GitHub Release](https://github.com/acltabontabon/Katha/releases).

To install:

1. Download `Katha-macos-universal-<tag>.zip` from the latest release.
2. Unzip and move `Katha.app` into `/Applications`.
3. Builds are currently **unsigned**, so the first launch may be blocked by Gatekeeper. Right-click `Katha.app` → **Open**, or allow it from **System Settings → Privacy & Security**.

### Not supported yet

- **Windows** and **Linux** — no official builds. Several runtime paths and UX flows in Katha are macOS-first (Keychain credentials, Ollama setup hints, app data layout), so cross-platform builds are not produced or tested in CI today.
