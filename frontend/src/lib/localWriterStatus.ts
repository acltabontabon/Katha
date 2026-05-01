import type { LocalAIDiagnostics } from "../types";

export type LocalWriterStatus =
  | "checking"
  | "ready"
  | "not_running"
  | "install_needed"
  | "start_needed"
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
      return "Local writer ready";
    case "checking":
      return "Checking local writer\u2026";
    case "not_running":
      return "Local writer unavailable";
    case "install_needed":
      return "Install local writer";
    case "start_needed":
      return "Start local writer";
    case "model_missing":
      return "Model missing";
    case "error":
      return "Local writer unavailable";
    default:
      return "Checking local writer\u2026";
  }
}

export function diagnosticsFromCheckPayload(raw: unknown): LocalAIDiagnostics | null {
  if (!raw || typeof raw !== "object") return null;
  const r = raw as Record<string, unknown>;
  const d = r.diagnostics;
  if (!d || typeof d !== "object") return null;
  const x = d as Record<string, unknown>;
  return {
    apiReachable: Boolean(x.apiReachable),
    apiEndpoint: String(x.apiEndpoint ?? ""),
    apiError: String(x.apiError ?? ""),
    cliFound: Boolean(x.cliFound),
    cliPath: String(x.cliPath ?? ""),
    expectedModel: String(x.expectedModel ?? ""),
    installedModels: Array.isArray(x.installedModels)
      ? x.installedModels.map((v) => String(v))
      : [],
    modelAvailable: Boolean(x.modelAvailable),
    lastCheckAt: String(x.lastCheckAt ?? ""),
    platform: String(x.platform ?? ""),
    appDataPath: String(x.appDataPath ?? ""),
  };
}

export const LOCAL_WRITER_FRESH_WINDOW_MS = FRESH_WINDOW_MS;
