import { useEffect, useState } from "react";
import { GetSourceProviderState } from "../../wailsjs/go/main/App";
import type { SourceProviderState } from "../types";

/** Loads configured/active source once for provider-aware UI copy. */
export function useSourceProvider() {
  const [state, setState] = useState<SourceProviderState | null>(null);

  useEffect(() => {
    let cancelled = false;
    void (async () => {
      try {
        const raw = await GetSourceProviderState();
        if (!cancelled) {
          setState(raw as unknown as SourceProviderState);
        }
      } catch {
        if (!cancelled) setState(null);
      }
    })();
    return () => {
      cancelled = true;
    };
  }, []);

  const active = (state?.active ?? "").trim();
  const activityLabel =
    active === "gitlab" ? "GitLab" : active === "github" ? "GitHub" : "source";

  return { state, active, activityLabel };
}
