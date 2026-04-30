import { motion } from "framer-motion";
import type { GenerationProgress } from "../types";

export const INITIAL_GENERATION_PROGRESS: GenerationProgress = {
  stage: "starting",
  label: "Reading your GitHub trail...",
  detail: "Getting ready to gather evidence for your chapter.",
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
export function GenerationLoadingCard({ progress, indeterminate: _indeterminate }: Props) {
  return (
    <div className="space-y-8">
      <motion.div
        initial={{ opacity: 0, y: 8 }}
        animate={{ opacity: 1, y: 0 }}
        transition={{ duration: 0.35, ease: "easeOut" }}
        className="rounded-3xl border border-parchment-200/70 bg-parchment-50/85 p-10 shadow-[0_1px_0_rgba(31,26,20,.04),0_10px_28px_-14px_rgba(31,26,20,.1)]"
      >
        <p className="flex items-center font-serif text-xl text-ink-800">
          Writing your Katha
          <WritingDots />
        </p>

        <div className="mt-5 space-y-1">
          <p className="text-sm font-medium text-ink-700">{progress.label}</p>
          {progress.detail ? <p className="text-sm text-ink-500">{progress.detail}</p> : null}
        </div>

        <div className="relative mt-6 h-1 w-full overflow-hidden rounded-full bg-parchment-200/60">
          <motion.div
            className="absolute inset-y-0 left-0 w-[45%] rounded-full bg-gradient-to-r from-transparent via-accent-400/50 to-transparent"
            animate={{ x: ["-40%", "140%"] }}
            transition={{ duration: 1.6, repeat: Infinity, ease: "easeInOut" }}
          />
        </div>
        <p className="mt-3 text-sm text-ink-500">
          Local AI is shaping this chapter step by step. Progress stays visible while the writer
          reads, synthesizes, and drafts.
        </p>
      </motion.div>

      <div className="space-y-4">
        <div className="katha-skeleton h-40 rounded-3xl bg-parchment-200/45" />
        <div className="grid gap-4 sm:grid-cols-2">
          <div className="katha-skeleton h-36 rounded-2xl bg-parchment-200/40" />
          <div className="katha-skeleton h-36 rounded-2xl bg-parchment-200/40" />
        </div>
      </div>
    </div>
  );
}
