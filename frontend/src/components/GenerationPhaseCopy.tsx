import { motion } from "framer-motion";
import {
  useGenerationPhaseDisplay,
  type GenerationPhaseDisplay,
} from "../hooks/useGenerationPhaseDisplay";
import type { GenerationProgress, RangePreset } from "../types";
import { LoadingTitle } from "./LoadingTitle";
import { AnimatePresence } from "./ui/AnimatePresence";

type Props = {
  active: boolean;
  preset: RangePreset;
  customFrom: string;
  customTo: string;
  progress: GenerationProgress | null;
  variant?: "card" | "compact";
  showDots?: boolean;
  /** Muted inline trail of completed step titles (off by default for a calmer card). */
  showCompletedSteps?: boolean;
  /** When set, phase copy comes from parent (avoids a second 1s tick interval). */
  phaseSnapshot?: GenerationPhaseDisplay | null;
};

export function GenerationPhaseCopy({
  active,
  preset,
  customFrom,
  customTo,
  progress,
  variant = "card",
  showDots = true,
  showCompletedSteps = false,
  phaseSnapshot = null,
}: Props) {
  const hookActive = phaseSnapshot == null && active;
  const hookResult = useGenerationPhaseDisplay({
    active: hookActive,
    preset,
    customFrom,
    customTo,
    progress,
  });
  const { phaseIndex, title, subtext, completedTitles } = phaseSnapshot ?? hookResult;

  const compact = variant === "compact";

  return (
    <div
      aria-live="polite"
      aria-atomic="true"
      className={compact ? "text-center" : "text-left"}
    >
      <AnimatePresence mode="wait" initial={false}>
        <motion.div
          key={phaseIndex}
          initial={{ opacity: 0, y: compact ? 3 : 4 }}
          animate={{ opacity: 1, y: 0 }}
          exit={{ opacity: 0, y: compact ? -2 : -4 }}
          transition={{ duration: 0.2, ease: "easeOut" }}
        >
          <LoadingTitle
            titleText={title}
            animatedEllipsis={showDots && !compact}
            className={
              compact
                ? "flex items-center justify-center gap-0 font-serif text-base font-medium text-ink-800"
                : "font-serif text-xl text-ink-800"
            }
          />
          <p
            className={
              compact
                ? "mx-auto mt-2 max-w-sm font-sans text-xs leading-relaxed text-ink-500"
                : "mt-4 w-full max-w-none font-sans text-sm leading-relaxed text-ink-500 [text-wrap:pretty]"
            }
          >
            {subtext}
          </p>
        </motion.div>
      </AnimatePresence>

      {showCompletedSteps && completedTitles.length > 0 ? (
        <div
          className={
            compact
              ? "mx-auto mt-3 flex max-w-sm flex-wrap items-center justify-center gap-x-2 gap-y-1"
              : "mt-3 flex flex-wrap items-center gap-x-2 gap-y-1"
          }
          aria-label="Steps so far"
        >
          {completedTitles.map((t, i) => (
            <span key={t} className="inline-flex items-center gap-x-2">
              {i > 0 ? (
                <span aria-hidden className="select-none text-ink-300">
                  ·
                </span>
              ) : null}
              <span className="font-sans text-sm text-ink-400">{t}</span>
            </span>
          ))}
        </div>
      ) : null}
    </div>
  );
}
