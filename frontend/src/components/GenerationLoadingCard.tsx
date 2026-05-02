import { motion, useReducedMotion } from "framer-motion";
import { useGenerationPhaseDisplay } from "../hooks/useGenerationPhaseDisplay";
import { generationProgressBarPercent, phaseCopyAt } from "../lib/generationPhaseCopy";
import type { GenerationProgress, RangePreset } from "../types";
import { GenerationPhaseCopy } from "./GenerationPhaseCopy";

const firstDefault = phaseCopyAt("default", 0);

export const INITIAL_GENERATION_PROGRESS: GenerationProgress = {
  stage: "starting",
  label: firstDefault.title,
  detail: firstDefault.subtext,
  progress: 0,
};

type Props = {
  progress: GenerationProgress;
  /** True when no backend events yet (after grace window) or pipeline is indeterminate. */
  indeterminate: boolean;
  preset: RangePreset;
  customFrom: string;
  customTo: string;
};

/**
 * Stable full-width loading surface for the main Generate Katha flow.
 * Avoid wrapping in AnimatePresence with opacity-0 enter/exit — parent mounts this
 * directly while `loading` is true so the shell never shows an empty frame.
 */
export function GenerationLoadingCard({
  progress,
  indeterminate,
  preset,
  customFrom,
  customTo,
}: Props) {
  const prefersReducedMotion = useReducedMotion();
  const phaseDisplay = useGenerationPhaseDisplay({
    active: true,
    preset,
    customFrom,
    customTo,
    progress,
  });
  const backendPct = Math.min(100, Math.max(0, progress.progress));
  const pct = generationProgressBarPercent(backendPct, phaseDisplay.phaseIndex);
  const showShimmer = indeterminate || pct < 8;

  return (
    <div className="space-y-8">
      <motion.div
        initial={{ opacity: 0 }}
        animate={{ opacity: 1 }}
        transition={{ duration: 0.2, ease: "easeOut" }}
        className="rounded-2xl border border-parchment-200/50 bg-parchment-50/80 px-8 py-8 sm:px-10 sm:py-10"
      >
        <GenerationPhaseCopy
          active
          preset={preset}
          customFrom={customFrom}
          customTo={customTo}
          progress={progress}
          variant="card"
          showDots
          phaseSnapshot={phaseDisplay}
        />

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
