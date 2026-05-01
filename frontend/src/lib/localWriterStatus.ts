export type LocalWriterStatus =
  | "checking"
  | "ready"
  | "not_running"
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
    case "model_missing":
      return "Model missing";
    case "error":
      return "Local writer unavailable";
    default:
      return "Checking local writer\u2026";
  }
}

export const LOCAL_WRITER_FRESH_WINDOW_MS = FRESH_WINDOW_MS;
