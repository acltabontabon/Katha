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

- **Backend**: Spring Boot 4.0.6 on Java 25 (REST + SSE), buildable as a GraalVM native image
- **Local AI**: [Spring AI](https://spring.io/projects/spring-ai) talking to local [Ollama](https://ollama.com) (default model `qwen3:8b`)
- **Persistence**: SQLite (xerial JDBC + JdbcTemplate); credentials in the macOS Keychain
- **Frontend**: React 18 + Vite + TypeScript + Tailwind CSS + Framer Motion
- The backend serves the built React app and the API on `http://localhost:8765`

## Building & Running

Katha is split into `katha-server/` (Spring Boot backend) and `frontend/` (React UI). The backend
expects the GraalVM JDK 25 (e.g. via SDKMAN at `~/.sdkman/candidates/java/current`); set `JAVA_HOME`
to it when running Maven.

### Run it (one command — the build compiles the UI and serves it)

```bash
cd katha-server && JAVA_HOME=~/.sdkman/candidates/java/current ./mvnw clean spring-boot:run
```

The Maven build downloads a pinned Node (into `.frontend-toolchain/`, first run only), runs the React
build into the backend's static resources, and serves the UI + API at `http://localhost:8765`.
Iterating on the backend only? Skip the frontend build with `-Dfrontend.skip=true`.

### Develop (hot-reload UI against the backend)

```bash
cd katha-server && JAVA_HOME=~/.sdkman/candidates/java/current ./mvnw spring-boot:run -Dfrontend.skip=true   # terminal 1
cd frontend && npm run dev                                                                                    # terminal 2 (Vite proxies /api → :8765)
```

### GraalVM native image

```bash
cd katha-server && JAVA_HOME=~/.sdkman/candidates/java/current ./mvnw -Pnative native:compile
./target/katha-server
```

### Prerequisites

- [Ollama](https://ollama.com) running locally with a model pulled (default `qwen3:8b`: `ollama pull qwen3:8b`).
- A GitHub and/or GitLab personal access token (entered in-app; stored in the macOS Keychain).

macOS is the primary target (Keychain credentials, Ollama launch hints, app-data layout under
`~/Library/Application Support/Katha`).
