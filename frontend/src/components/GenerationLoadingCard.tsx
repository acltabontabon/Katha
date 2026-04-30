import { motion, useReducedMotion } from "framer-motion";
import type { GenerationProgress } from "../types";

export const INITIAL_GENERATION_PROGRESS: GenerationProgress = {
  stage: "starting",
  label: "Reading your GitHub trail...",
  detail: "Gathering what happened so we can write your chapter.",
  progress: 0,
};

type Props = {
  progress: GenerationProgress;
  /** True when no backend events yet (after grace window) or pipeline is indeterminate. */
  indeterminate: boolean;
};

function WritingDots() {
  return (
    <span className="inline-flex gap-0.5 pl-0.5" aria-hidden>
      {[0, 1, 2].map((i) => (
        <motion.span
          key={i}
          className="inline-block h-1 w-1 rounded-full bg-accent-500/80"
          animate={{ opacity: [0.25, 1, 0.25], y: [0, -2, 0] }}
          transition={{
            duration: 1.1,
            repeat: Infinity,
            ease: "easeInOut",
            delay: i * 0.15,
          }}
        />
      ))}
    </span>
  );
}

/**
 * Stable full-width loading surface for the main Generate Katha flow.
 * Avoid wrapping in AnimatePresence with opacity-0 enter/exit — parent mounts this
 * directly while `loading` is true so the shell never shows an empty frame.
 */
export function GenerationLoadingCard({ progress, indeterminate }: Props) {
  const prefersReducedMotion = useReducedMotion();
  const pct = Math.min(100, Math.max(0, progress.progress));
  const showShimmer = indeterminate || pct < 8;

  const repoHint =
    typeof progress.current === "number" &&
    typeof progress.total === "number" &&
    progress.total > 0
      ? ` (${progress.current}/${progress.total})`
      : "";

  return (
    <div className="space-y-8">
      <motion.div
        initial={{ opacity: 0, y: 8 }}
        animate={{ opacity: 1, y: 0 }}
        transition={{ duration: 0.35, ease: "easeOut" }}
        className="rounded-2xl border border-parchment-200/50 bg-parchment-50/80 px-8 py-8 sm:px-10 sm:py-10"
      >
        <p className="flex items-center font-serif text-xl text-ink-800">
          Writing your Katha
          <WritingDots />
        </p>

        <div className="mt-5 space-y-1">
          <p className="text-sm font-medium text-ink-700">
            {progress.label}
            {repoHint}
          </p>
          {progress.detail ? <p className="text-sm text-ink-500">{progress.detail}</p> : null}
        </div>

        <div className="relative mt-6 h-1.5 w-full overflow-hidden rounded-full bg-parchment-200/70">
          <motion.div
            className="absolute inset-y-0 left-0 rounded-full bg-accent-500/85"
            initial={false}
            animate={{
              width: `${pct}%`,
            }}
            transition={{
              duration: prefersReducedMotion ? 0 : 0.45,
              ease: [0.22, 1, 0.36, 1],
            }}
          />
          {!prefersReducedMotion && showShimmer ? (
            <motion.div
              className="pointer-events-none absolute inset-y-0 left-0 w-[55%] rounded-full bg-gradient-to-r from-transparent via-white/35 to-transparent"
              animate={{ x: ["-55%", "220%"] }}
              transition={{ duration: 1.55, repeat: Infinity, ease: "easeInOut" }}
            />
          ) : null}
        </div>
        <p className="mt-4 text-sm leading-relaxed text-ink-500">
          Katha is shaping this chapter in stages — from understanding your work to drafting the
          narrative.
        </p>
      </motion.div>

      <div className="space-y-4">
        <div className="katha-skeleton h-36 rounded-2xl bg-parchment-200/45" />
        <div className="grid gap-4 sm:grid-cols-2">
          <div className="katha-skeleton h-32 rounded-2xl bg-parchment-200/40" />
          <div className="katha-skeleton h-32 rounded-2xl bg-parchment-200/40" />
        </div>
      </div>
    </div>
  );
}
