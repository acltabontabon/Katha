import { motion } from "framer-motion";
import { BookMarked, Sparkles } from "lucide-react";
import { useRef } from "react";
import { rangePhraseForCta } from "../lib/rangeCtaLabel";
import type { GenerationProgress, RangePreset } from "../types";
import { StoryRangeNarrative, type StoryRangeNarrativeHandle } from "./StoryRangeNarrative";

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
  const narrativeRef = useRef<StoryRangeNarrativeHandle>(null);
  const rangePhrase = rangePhraseForCta(preset, customFrom, customTo);
  const ctaLabel = loading ? "Writing…" : `Generate Katha for ${rangePhrase}`;

  const handlePrimaryClick = () => {
    if (loading) return;
    if (preset === "custom" && (!customFrom || !customTo)) {
      narrativeRef.current?.openNextEmptyPicker();
      return;
    }
    void onGenerate();
  };

  const linkClass =
    "border-0 bg-transparent p-0 font-medium text-ink-500 underline decoration-parchment-300/90 underline-offset-[3px] transition-colors duration-150 ease-out hover:text-ink-700 hover:decoration-parchment-400/80";

  return (
    <motion.div
      initial={{ opacity: 0, y: 14 }}
      animate={{ opacity: 1, y: 0 }}
      transition={{ duration: 0.4, ease: [0.22, 1, 0.36, 1] }}
      layout
      className="relative flex min-h-[22rem] flex-col items-center justify-center rounded-3xl border border-parchment-200/60 bg-gradient-to-b from-parchment-50/98 via-parchment-50/90 to-parchment-100/70 px-8 py-14 text-center shadow-[inset_0_1px_0_rgba(255,255,255,.65),0_24px_56px_-32px_rgba(31,26,20,.1)]"
    >
      <motion.div
        initial={{ scale: 0.92, opacity: 0 }}
        animate={{ scale: 1, opacity: 1 }}
        transition={{ delay: 0.06, duration: 0.35, ease: "easeOut" }}
        className="mb-6 flex h-[4.5rem] w-[4.5rem] items-center justify-center rounded-2xl bg-parchment-200/45 text-accent-600 ring-1 ring-parchment-200/50"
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

      <div className="mt-10 w-full sm:mt-11">
        <StoryRangeNarrative
          ref={narrativeRef}
          preset={preset}
          onPresetChange={onPresetChange}
          customFrom={customFrom}
          customTo={customTo}
          onCustomFromChange={onCustomFromChange}
          onCustomToChange={onCustomToChange}
        />
      </div>

      <button
        type="button"
        disabled={loading}
        onClick={handlePrimaryClick}
        className="group mt-10 inline-flex max-w-full min-w-0 items-center gap-2.5 rounded-2xl bg-accent-600 px-6 py-3.5 text-base font-semibold text-white shadow-[0_1px_0_rgba(255,255,255,.2)_inset,0_6px_22px_-8px_rgba(180,87,31,.42)] transition-[transform,box-shadow,opacity] duration-200 ease-out hover:scale-[1.02] hover:shadow-[0_1px_0_rgba(255,255,255,.22)_inset,0_14px_36px_-12px_rgba(180,87,31,.48)] active:scale-[0.99] disabled:pointer-events-none disabled:opacity-60 disabled:hover:scale-100 disabled:hover:shadow-[0_1px_0_rgba(255,255,255,.2)_inset,0_6px_22px_-8px_rgba(180,87,31,.42)] sm:mt-11 sm:px-8"
      >
        <Sparkles
          className={`h-5 w-5 shrink-0 transition-[transform,opacity] duration-200 ease-out group-hover:-translate-y-px group-hover:opacity-90 ${loading ? "animate-pulse" : ""}`}
          strokeWidth={2}
          aria-hidden
        />
        <span className="min-w-0 text-balance">{ctaLabel}</span>
      </button>

      {loading ? (
        <>
          <p className="mt-5 max-w-sm font-sans text-xs leading-relaxed text-ink-400">
            {progress?.detail ||
              progress?.label ||
              "We'll turn your recent work into a story — this can take a little while on local AI."}
          </p>
          <motion.div
            initial={{ opacity: 0, height: 0 }}
            animate={{ opacity: 1, height: "auto" }}
            transition={{ duration: 0.2, ease: "easeOut" }}
            className="mt-5 w-full max-w-sm"
          >
            <div className="relative h-1 w-full overflow-hidden rounded-full bg-parchment-200/60">
              <motion.div
                className="absolute inset-y-0 left-0 w-[45%] rounded-full bg-gradient-to-r from-transparent via-accent-400/50 to-transparent"
                animate={{ x: ["-40%", "140%"] }}
                transition={{ duration: 1.55, repeat: Infinity, ease: "easeInOut" }}
              />
            </div>
          </motion.div>
        </>
      ) : (
        <p className="mt-5 max-w-md font-sans text-xs leading-relaxed text-ink-400">
          Uses your GitHub activity for the period you choose
          {showPastChaptersLink ? (
            <>
              {" "}
              ·{" "}
              <button type="button" onClick={onOpenPastChapters} className={linkClass}>
                Earlier chapters
              </button>
            </>
          ) : null}
          {" "}
          ·{" "}
          <button type="button" onClick={onOpenSetup} className={linkClass}>
            Manage connection
          </button>
        </p>
      )}
    </motion.div>
  );
}
