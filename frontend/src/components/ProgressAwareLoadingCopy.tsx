import { motion } from "framer-motion";
import { useEffect, useState } from "react";
import {
  GENERATION_LOADING_MESSAGES,
  messageBucketFromPercent,
  type GenerationMessageBucket,
} from "../lib/generationLoadingMessages";
import { LoadingTitle } from "./LoadingTitle";
import { AnimatePresence } from "./ui/AnimatePresence";

type Props = {
  progressPercent: number;
  /** Smaller type for empty-state composer under the CTA. */
  variant?: "card" | "compact";
  /** Stepped ellipsis after the header (card only). */
  showDots?: boolean;
};

/**
 * Header + body copy that advances only when crossing progress thresholds,
 * with a short crossfade so messaging stays aligned with the bar.
 */
export function ProgressAwareLoadingCopy({
  progressPercent,
  variant = "card",
  showDots = true,
}: Props) {
  const [bucket, setBucket] = useState<GenerationMessageBucket>(() =>
    messageBucketFromPercent(progressPercent),
  );

  useEffect(() => {
    const next = messageBucketFromPercent(progressPercent);
    setBucket((prev) => (next !== prev ? next : prev));
  }, [progressPercent]);

  const copy = GENERATION_LOADING_MESSAGES[bucket];
  const compact = variant === "compact";

  return (
    <div
      aria-live="polite"
      aria-atomic="true"
      className={compact ? "text-center" : "text-left"}
    >
      <AnimatePresence mode="wait">
        <motion.div
          key={bucket}
          initial={{ opacity: 0, y: compact ? 3 : 5 }}
          animate={{ opacity: 1, y: 0 }}
          exit={{ opacity: 0, y: compact ? -2 : -4 }}
          transition={{ duration: 0.26, ease: [0.22, 1, 0.36, 1] }}
        >
          <LoadingTitle
            titleText={copy.header}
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
                : "mt-4 max-w-md font-sans text-sm leading-relaxed text-ink-500"
            }
          >
            {copy.body}
          </p>
        </motion.div>
      </AnimatePresence>
    </div>
  );
}
