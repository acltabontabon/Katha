import { motion } from "framer-motion";
import type { GenerationProgress } from "../types";

export const INITIAL_GENERATION_PROGRESS: GenerationProgress = {
  stage: "starting",
  label: "Preparing your Katha...",
  detail: "Getting ready to read your activity.",
  progress: 0,
};

type Props = {
  progress: GenerationProgress;
  /** True when no backend events yet (after grace window) or pipeline is indeterminate. */
  indeterminate: boolean;
};

function barPercent(p: GenerationProgress): number {
  const n =
    typeof p.progress === "number" && Number.isFinite(p.progress) ? p.progress : 0;
  if (p.stage === "complete") {
    return 100;
  }
  if (p.stage === "failed") {
    return Math.min(99, Math.max(0, n));
  }
  return Math.min(99, Math.max(0, n));
}

/**
 * Stable full-width loading surface for the main Generate Katha flow.
 * Avoid wrapping in AnimatePresence with opacity-0 enter/exit — parent mounts this
 * directly while `loading` is true so the shell never shows an empty frame.
 */
export function GenerationLoadingCard({ progress, indeterminate }: Props) {
  const pct = barPercent(progress);

  return (
    <div className="space-y-8">
      <div className="rounded-3xl border border-parchment-200/90 bg-parchment-50/90 p-10 shadow-paper">
        <p className="font-serif text-xl text-ink-800">Writing your story...</p>

        <div className="mt-4 space-y-1">
          {indeterminate ? (
            <p className="text-sm font-semibold text-accent-600">In progress</p>
          ) : (
            <p className="text-sm font-semibold text-accent-700">{pct}%</p>
          )}
          <p className="text-sm font-medium text-ink-700">{progress.label}</p>
          {progress.detail ? (
            <p className="text-sm text-ink-500">{progress.detail}</p>
          ) : null}
        </div>

        <div className="relative mt-5 h-1.5 w-full overflow-hidden rounded-full bg-parchment-200/70">
          {indeterminate ? (
            <motion.div
              className="absolute inset-y-0 left-0 w-1/3 rounded-full bg-gradient-to-r from-transparent via-accent-400/90 to-transparent"
              animate={{ x: ["-30%", "130%"] }}
              transition={{ duration: 1.35, repeat: Infinity, ease: "easeInOut" }}
            />
          ) : (
            <motion.div
              className="h-full rounded-full bg-accent-500/80"
              initial={false}
              animate={{ width: `${pct}%` }}
              transition={{ duration: 0.45, ease: "easeOut" }}
            />
          )}
        </div>
        <p className="mt-2 text-sm text-ink-500">
          {indeterminate
            ? "This can take a little while on local AI — your progress will update as soon as the writer reports in."
            : "This usually takes a little while on local AI."}
        </p>
      </div>

      <div className="space-y-4">
        <div className="h-40 animate-pulse rounded-3xl bg-parchment-200/60" />
        <div className="grid gap-4 sm:grid-cols-2">
          <div className="h-36 animate-pulse rounded-2xl bg-parchment-200/50" />
          <div className="h-36 animate-pulse rounded-2xl bg-parchment-200/50" />
        </div>
      </div>
    </div>
  );
}
