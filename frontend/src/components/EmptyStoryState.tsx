import { motion } from "framer-motion";
import { BookMarked, Sparkles } from "lucide-react";
import { rangePhraseForCta } from "../lib/rangeCtaLabel";
import type { GenerationProgress, RangePreset } from "../types";
import { TimeRangeTabs } from "./TimeRangeTabs";

type Props = {
  onGenerate: () => void;
  loading?: boolean;
  progress?: GenerationProgress | null;
  preset: RangePreset;
  onPresetChange: (value: RangePreset) => void;
  customFrom: string;
  customTo: string;
  onCustomFromChange: (value: string) => void;
  onCustomToChange: (value: string) => void;
  onOpenSetup: () => void;
  onOpenPastChapters: () => void;
  showPastChaptersLink: boolean;
};

export function EmptyStoryState({
  onGenerate,
  loading = false,
  progress = null,
  preset,
  onPresetChange,
  customFrom,
  customTo,
  onCustomFromChange,
  onCustomToChange,
  onOpenSetup,
  onOpenPastChapters,
  showPastChaptersLink,
}: Props) {
  const customIncomplete = preset === "custom" && (!customFrom || !customTo);
  const rangePhrase = rangePhraseForCta(preset, customFrom, customTo);
  const ctaLabel = loading
    ? "Writing…"
    : customIncomplete
      ? "Choose start and end dates"
      : `Generate Katha for ${rangePhrase}`;

  return (
    <motion.div
      initial={{ opacity: 0, y: 14 }}
      animate={{ opacity: 1, y: 0 }}
      transition={{ duration: 0.4, ease: [0.22, 1, 0.36, 1] }}
      layout
      className="flex min-h-[22rem] flex-col items-center justify-center rounded-3xl border border-dashed border-parchment-300/90 bg-gradient-to-b from-parchment-50/95 to-parchment-100/50 px-8 py-14 text-center shadow-[inset_0_1px_0_rgba(255,255,255,.6),0_12px_40px_-20px_rgba(31,26,20,.1)]"
    >
      <motion.div
        initial={{ scale: 0.92, opacity: 0 }}
        animate={{ scale: 1, opacity: 1 }}
        transition={{ delay: 0.06, duration: 0.35, ease: "easeOut" }}
        className="mb-6 flex h-[4.5rem] w-[4.5rem] items-center justify-center rounded-2xl bg-parchment-200/55 text-accent-600 ring-1 ring-parchment-200/60"
      >
        <BookMarked className="h-9 w-9" strokeWidth={1.5} />
      </motion.div>
      <h2 className="font-serif text-2xl font-semibold tracking-tight text-ink-900 sm:text-[1.75rem]">
        Your first chapter awaits
      </h2>
      <p className="mt-3 max-w-md font-sans text-sm leading-relaxed text-ink-500">
        We&apos;ll turn your recent work into a readable story — grounded in what you actually shipped, not a wall
        of logs.
      </p>

      <div className="mt-8 w-full max-w-md text-left">
        <TimeRangeTabs
          variant="hero"
          preset={preset}
          onPresetChange={onPresetChange}
          customFrom={customFrom}
          customTo={customTo}
          onCustomFromChange={onCustomFromChange}
          onCustomToChange={onCustomToChange}
        />
      </div>

      <motion.button
        type="button"
        layout
        disabled={loading || customIncomplete}
        whileHover={loading || customIncomplete ? undefined : { scale: 1.02, y: -1 }}
        whileTap={loading || customIncomplete ? undefined : { scale: 0.99 }}
        transition={{ type: "spring", stiffness: 420, damping: 28 }}
        onClick={() => void onGenerate()}
        className="mt-8 inline-flex max-w-full items-center gap-2.5 rounded-2xl bg-accent-600 px-6 py-3.5 text-base font-semibold text-white shadow-[0_1px_0_rgba(255,255,255,.2)_inset,0_6px_20px_-6px_rgba(180,87,31,.45)] transition-shadow hover:shadow-[0_1px_0_rgba(255,255,255,.2)_inset,0_10px_28px_-8px_rgba(180,87,31,.5)] disabled:pointer-events-none disabled:opacity-60 sm:px-8"
      >
        <Sparkles
          className={`h-5 w-5 shrink-0 ${loading ? "animate-pulse" : ""}`}
          strokeWidth={2}
          aria-hidden
        />
        <span className="min-w-0 text-balance">{ctaLabel}</span>
      </motion.button>
      <p className="mt-4 max-w-sm font-sans text-xs leading-relaxed text-ink-400">
        {loading
          ? progress?.detail ||
            progress?.label ||
            "We'll turn your recent work into a story — this can take a little while on local AI."
          : "Uses your connected GitHub activity for the period you select."}
      </p>

      {loading ? (
        <motion.div
          initial={{ opacity: 0, height: 0 }}
          animate={{ opacity: 1, height: "auto" }}
          transition={{ duration: 0.28 }}
          className="mt-6 w-full max-w-sm"
        >
          <div className="relative h-1 w-full overflow-hidden rounded-full bg-parchment-200/60">
            <motion.div
              className="absolute inset-y-0 left-0 w-[45%] rounded-full bg-gradient-to-r from-transparent via-accent-400/50 to-transparent"
              animate={{ x: ["-40%", "140%"] }}
              transition={{ duration: 1.55, repeat: Infinity, ease: "easeInOut" }}
            />
          </div>
        </motion.div>
      ) : null}

      <div className="mt-8 flex flex-wrap items-center justify-center gap-x-5 gap-y-1 font-sans text-xs text-ink-400">
        {showPastChaptersLink ? (
          <button
            type="button"
            onClick={onOpenPastChapters}
            className="rounded-md px-0.5 underline-offset-2 transition-colors hover:text-ink-600 hover:underline"
          >
            Reading history
          </button>
        ) : null}
        <button
          type="button"
          onClick={onOpenSetup}
          className="rounded-md px-0.5 underline-offset-2 transition-colors hover:text-ink-600 hover:underline"
        >
          Settings &amp; setup
        </button>
      </div>
    </motion.div>
  );
}
