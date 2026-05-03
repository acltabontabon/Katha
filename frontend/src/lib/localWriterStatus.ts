import type { LocalAIDiagnostics } from "../types";

export type LocalWriterStatus =
  | "checking"
  | "ready"
  | "server_running_cli_missing"
  | "not_installed"
  | "not_running"
  | "endpoint_unreachable"
  | "model_missing"
  | "error";

export type LocalWriterMeta = {
  modelName: string;
  endpoint: string;
  lastCheckedAt: string | null;
  errorMessage?: string;
};

const STORAGE_KEY = "katha:lastWriterReady";
const FRESH_WINDOW_MS = 10 * 60 * 1000;

type CachedReady = {
  ready: boolean;
  checkedAt: string;
  modelName: string;
  endpoint: string;
};

export function readReadyCache(): CachedReady | null {
  if (typeof window === "undefined") return null;
  try {
    const raw = window.localStorage.getItem(STORAGE_KEY);
    if (!raw) return null;
    const parsed = JSON.parse(raw) as Partial<CachedReady>;
    if (
      typeof parsed.ready !== "boolean" ||
      typeof parsed.checkedAt !== "string" ||
      typeof parsed.modelName !== "string" ||
      typeof parsed.endpoint !== "string"
    ) {
      return null;
    }
    return {
      ready: parsed.ready,
      checkedAt: parsed.checkedAt,
      modelName: parsed.modelName,
      endpoint: parsed.endpoint,
    };
  } catch {
    return null;
  }
}

export function writeReadyCache(entry: CachedReady): void {
  if (typeof window === "undefined") return;
  try {
    window.localStorage.setItem(STORAGE_KEY, JSON.stringify(entry));
  } catch {
    /* ignore quota/serialization errors */
  }
}

export function clearReadyCache(): void {
  if (typeof window === "undefined") return;
  try {
    window.localStorage.removeItem(STORAGE_KEY);
  } catch {
    /* ignore */
  }
}

export function isCacheFresh(
  cache: CachedReady | null,
  modelName: string,
  endpoint: string,
  now: number = Date.now(),
): boolean {
  if (!cache || !cache.ready) return false;
  if (cache.modelName !== modelName) return false;
  if (cache.endpoint !== endpoint) return false;
  const checkedAtMs = Date.parse(cache.checkedAt);
  if (Number.isNaN(checkedAtMs)) return false;
  return now - checkedAtMs <= FRESH_WINDOW_MS;
}

export function statusLabel(status: LocalWriterStatus): string {
  switch (status) {
    case "ready":
      return "Your local writer is ready";
    case "server_running_cli_missing":
      return "Your local writer is ready (CLI optional)";
    case "checking":
      return "Checking local writer\u2026";
    case "not_installed":
      return "Install Ollama";
    case "not_running":
      return "Start Ollama server";
    case "endpoint_unreachable":
      return "Endpoint unreachable";
    case "model_missing":
      return "Model missing";
    case "error":
      return "Local writer unavailable";
    default:
      return "Checking local writer\u2026";
  }
}

/** Shorter copy for manuscript-style UI (continuation chapter). */
export function statusLabelBrief(status: LocalWriterStatus): string {
  switch (status) {
    case "ready":
      return "Local writer ready";
    case "server_running_cli_missing":
      return "Local writer ready";
    case "checking":
      return "Checking local writer\u2026";
    case "not_installed":
      return "Install Ollama";
    case "not_running":
      return "Start Ollama";
    case "endpoint_unreachable":
      return "Writer unreachable";
    case "model_missing":
      return "Model missing";
    case "error":
      return "Writer unavailable";
    default:
      return "Checking local writer\u2026";
  }
}

const ALLOWED_STATUSES: LocalWriterStatus[] = [
  "checking",
  "ready",
  "server_running_cli_missing",
  "not_installed",
  "not_running",
  "endpoint_unreachable",
  "model_missing",
  "error",
];

export function parseLocalWriterStatus(raw: unknown): LocalWriterStatus {
  if (typeof raw !== "string") return "error";
  if ((ALLOWED_STATUSES as string[]).includes(raw)) return raw as LocalWriterStatus;
  if (raw === "install_needed") return "not_installed";
  if (raw === "start_needed") return "not_running";
  return "error";
}

export function diagnosticsFromCheckPayload(raw: unknown): LocalAIDiagnostics | null {
  if (!raw || typeof raw !== "object") return null;
  const r = raw as Record<string, unknown>;
  const d = r.diagnostics;
  if (!d || typeof d !== "object") return null;
  const x = d as Record<string, unknown>;
  return {
    apiReachable: Boolean(x.apiReachable),
    apiServerStatus: String(x.apiServerStatus ?? ""),
    apiEndpoint: String(x.apiEndpoint ?? ""),
    apiError: String(x.apiError ?? ""),
    desktopAppFound: Boolean(x.desktopAppFound),
    desktopAppPath: String(x.desktopAppPath ?? ""),
    cliFound: Boolean(x.cliFound),
    cliPath: String(x.cliPath ?? ""),
    cliStatus: String(x.cliStatus ?? ""),
    runningProcesses: Array.isArray(x.runningProcesses)
      ? x.runningProcesses.map((v) => {
          const p = (v ?? {}) as Record<string, unknown>;
          return {
            pid: Number(p.pid ?? 0),
            command: String(p.command ?? ""),
          };
        })
      : [],
    expectedModel: String(x.expectedModel ?? ""),
    installedModels: Array.isArray(x.installedModels)
      ? x.installedModels.map((v) => String(v))
      : [],
    modelAvailable: Boolean(x.modelAvailable),
    modelStatus: String(x.modelStatus ?? ""),
    readiness: String(x.readiness ?? ""),
    canGenerate: Boolean(x.canGenerate),
    canInstall: Boolean(x.canInstall),
    canStart: Boolean(x.canStart),
    canPullModel: Boolean(x.canPullModel),
    lastCheckAt: String(x.lastCheckAt ?? ""),
    platform: String(x.platform ?? ""),
    appDataPath: String(x.appDataPath ?? ""),
  };
}

export const LOCAL_WRITER_FRESH_WINDOW_MS = FRESH_WINDOW_MS;
