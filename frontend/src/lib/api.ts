// HTTP client that replaces the generated Wails bindings (`wailsjs/go/app/App`).
//
// Every export keeps the SAME name and signature as the old Wails method, so the React components
// only had to change their import path. Calls hit the Spring Boot backend at `/api/*` (proxied to
// :8765 by Vite in dev, same-origin in production).

import type {
  ChapterSummary,
  GitHubVerificationResult,
  GitLabVerificationResult,
  KathaEntry,
  SetupStatus,
  SourceProviderState,
} from "../types";
import { emit, GENERATION_PROGRESS, SETUP_PROGRESS } from "./events";

const BASE = "/api";

async function getJson<T>(path: string): Promise<T> {
  const res = await fetch(BASE + path, { headers: { Accept: "application/json" } });
  if (!res.ok) {
    throw new Error(`GET ${path} failed: ${res.status}`);
  }
  return (await res.json()) as T;
}

async function postJson<T>(path: string, body?: unknown): Promise<T> {
  const res = await fetch(BASE + path, {
    method: "POST",
    headers: { "Content-Type": "application/json", Accept: "application/json" },
    body: body === undefined ? undefined : JSON.stringify(body),
  });
  if (!res.ok) {
    throw new Error(`POST ${path} failed: ${res.status}`);
  }
  if (res.status === 204) {
    return undefined as T;
  }
  const text = await res.text();
  return (text ? JSON.parse(text) : undefined) as T;
}

async function del(path: string): Promise<void> {
  const res = await fetch(BASE + path, { method: "DELETE" });
  if (!res.ok) {
    throw new Error(`DELETE ${path} failed: ${res.status}`);
  }
}

// ---- Chapters --------------------------------------------------------------

export function RecentChapters(limit: number): Promise<ChapterSummary[]> {
  return getJson(`/chapters?limit=${encodeURIComponent(limit)}`);
}

export function GetChapter(id: string): Promise<KathaEntry> {
  return getJson(`/chapters/${encodeURIComponent(id)}`);
}

export function DeleteChapter(id: string): Promise<void> {
  return del(`/chapters/${encodeURIComponent(id)}`);
}

export function DeleteAllChapters(): Promise<void> {
  return del(`/chapters`);
}

export async function GetAppVersion(): Promise<string> {
  return (await getJson<{ version: string }>(`/app/version`)).version;
}

export async function GetLocalDataPath(): Promise<string> {
  return (await getJson<{ path: string }>(`/app/local-data-path`)).path;
}

// ---- Setup / startup -------------------------------------------------------

export function GetSetupStatus(): Promise<SetupStatus> {
  return getJson(`/setup/status`);
}

// Returns the LocalWriterStatusDTO object (callers read fields like `.status` off it).
export function CheckLocalWriter(): Promise<Record<string, unknown>> {
  return getJson(`/setup/local-writer`);
}

export interface StartupContext {
  setupCompleted: boolean;
  githubConnected: boolean;
  gitlabConnected: boolean;
  activeSourceProvider?: string;
  githubUsername: string;
  githubAvatarUrl: string;
  gitlabUsername?: string;
  gitlabAvatarUrl?: string;
  gitlabHost?: string;
  selectedDefaultRange: string;
  modelName: string;
  ollamaEndpoint: string;
  lastKnownLocalAIReady: boolean;
  lastLocalAIReadyAt: string;
  hasSavedChapters: boolean;
}

export function GetStartupContext(): Promise<StartupContext> {
  return getJson(`/startup`);
}

// POST /api/setup/run streams SetupStatus updates as SSE. Each is forwarded to
// "katha:setup-progress" subscribers; the last one received is the final status.
export async function RunSetup(modelName: string): Promise<SetupStatus> {
  const res = await fetch(`${BASE}/setup/run`, {
    method: "POST",
    headers: { "Content-Type": "application/json", Accept: "text/event-stream" },
    body: JSON.stringify({ modelName }),
  });
  if (!res.ok || !res.body) {
    throw new Error(`setup/run failed: ${res.status}`);
  }
  const reader = res.body.getReader();
  const decoder = new TextDecoder();
  let buffer = "";
  let last: SetupStatus | null = null;
  const handle = (jsonText: string) => {
    let status: SetupStatus;
    try {
      status = JSON.parse(jsonText) as SetupStatus;
    } catch {
      return;
    }
    last = status;
    emit(SETUP_PROGRESS, status);
  };
  for (;;) {
    const { done, value } = await reader.read();
    if (done) break;
    buffer += decoder.decode(value, { stream: true });
    let sep: number;
    while ((sep = buffer.indexOf("\n\n")) >= 0) {
      const frame = buffer.slice(0, sep);
      buffer = buffer.slice(sep + 2);
      for (const line of frame.split("\n")) {
        const trimmed = line.startsWith("data:") ? line.slice(5).trim() : "";
        if (trimmed) handle(trimmed);
      }
    }
  }
  if (!last) {
    throw new Error("Setup ended without a status.");
  }
  return last;
}

export async function RunModelTest(): Promise<SetupStatus> {
  const status = await postJson<SetupStatus>(`/setup/test`, {});
  emit(SETUP_PROGRESS, status);
  return status;
}

export function SetSelectedDefaultRange(rangePreset: string): Promise<void> {
  return postJson(`/setup/default-range`, { value: rangePreset });
}

export function SetWriterModel(model: string): Promise<void> {
  return postJson(`/setup/writer-model`, { value: model });
}

export function OpenGitHubTokenSettings(): Promise<void> {
  // Open directly from the renderer: in the Electron shell this is routed to the system browser by
  // the main process's window-open handler; in a plain browser it opens a new tab. (The old backend
  // round-trip used java.awt.Desktop, which is unavailable in the GraalVM native image and 500s.)
  window.open("https://github.com/settings/tokens", "_blank", "noopener,noreferrer");
  return Promise.resolve();
}

// ---- Source providers ------------------------------------------------------

export function VerifyGitHubToken(token: string): Promise<GitHubVerificationResult> {
  return postJson(`/source/github/verify`, { token });
}

export function RemoveGitHubToken(): Promise<void> {
  return postJson(`/source/github/remove`, {});
}

export function VerifyGitLabToken(
  host: string,
  token: string,
  scope: string,
  groupPath: string,
  projectPathsCSV: string,
  includeArchived: boolean,
  includeMRs: boolean,
  includeIssues: boolean,
  commitEmailAliases: string,
): Promise<GitLabVerificationResult> {
  return postJson(`/source/gitlab/verify`, {
    host,
    token,
    scope,
    groupPath,
    projectPathsCsv: projectPathsCSV,
    includeArchived,
    includeMrs: includeMRs,
    includeIssues,
    commitEmailAliases,
  });
}

export function RemoveGitLabToken(): Promise<void> {
  return postJson(`/source/gitlab/remove`, {});
}

export function SetActiveSourceProvider(providerID: string): Promise<void> {
  return postJson(`/source/active`, { provider: providerID });
}

export function GetSourceProviderState(): Promise<SourceProviderState> {
  return getJson(`/source/state`);
}

// ---- Generation (SSE) ------------------------------------------------------

// POST /api/write-katha streams progress as SSE. We forward each progress event to subscribers of
// "katha:generation-progress" (so existing EventsOn handlers keep working) and resolve with the
// finished chapter on the terminal `complete` event — preserving the old WriteKatha return value.
export async function WriteKatha(
  preset: string,
  fromISO: string,
  toISO: string,
  mockTheme: string,
): Promise<KathaEntry> {
  const res = await fetch(`${BASE}/write-katha`, {
    method: "POST",
    headers: { "Content-Type": "application/json", Accept: "text/event-stream" },
    body: JSON.stringify({ preset, from: fromISO, to: toISO, mockTheme }),
  });
  if (!res.ok || !res.body) {
    throw new Error(`write-katha failed: ${res.status}`);
  }

  const reader = res.body.getReader();
  const decoder = new TextDecoder();
  let buffer = "";
  let result: KathaEntry | null = null;

  const handleEvent = (jsonText: string) => {
    let evt: Record<string, unknown>;
    try {
      evt = JSON.parse(jsonText);
    } catch {
      return;
    }
    const stage = evt.stage as string | undefined;
    if (stage === "complete" && evt.data) {
      result = evt.data as KathaEntry;
      return;
    }
    if (stage === "failed") {
      const detail = typeof evt.detail === "string" ? evt.detail : "Generation failed.";
      throw new Error(detail);
    }
    emit(GENERATION_PROGRESS, evt);
  };

  // SSE frames are separated by a blank line; each "data:" line carries one JSON object.
  for (;;) {
    const { done, value } = await reader.read();
    if (done) {
      break;
    }
    buffer += decoder.decode(value, { stream: true });
    let sep: number;
    while ((sep = buffer.indexOf("\n\n")) >= 0) {
      const frame = buffer.slice(0, sep);
      buffer = buffer.slice(sep + 2);
      for (const line of frame.split("\n")) {
        const trimmed = line.startsWith("data:") ? line.slice(5).trim() : "";
        if (trimmed) {
          handleEvent(trimmed);
        }
      }
    }
  }

  if (!result) {
    throw new Error("Generation ended without a chapter.");
  }
  return result;
}
