import { motion } from "framer-motion";
import { BookMarked } from "lucide-react";
import type { LocalWriterStatus } from "../lib/localWriterStatus";
import type { GenerationProgress, RangePreset } from "../types";
import { ChapterScopeComposer } from "./ChapterScopeComposer";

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
  localWriterStatus?: LocalWriterStatus;
  onRetryLocalWriter?: () => void;
  generationIndeterminate?: boolean;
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
  localWriterStatus,
  onRetryLocalWriter,
  generationIndeterminate = false,
}: Props) {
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
        <ChapterScopeComposer
          mode="empty"
          preset={preset}
          onPresetChange={onPresetChange}
          customFrom={customFrom}
          customTo={customTo}
          onCustomFromChange={onCustomFromChange}
          onCustomToChange={onCustomToChange}
          loading={loading}
          onPrimaryAction={onGenerate}
          progress={progress}
          onOpenSetup={onOpenSetup}
          onOpenPastChapters={onOpenPastChapters}
          showPastChaptersLink={showPastChaptersLink}
          localWriterStatus={localWriterStatus}
          onRetryLocalWriter={onRetryLocalWriter}
          generationIndeterminate={generationIndeterminate}
        />
      </div>
    </motion.div>
  );
}
