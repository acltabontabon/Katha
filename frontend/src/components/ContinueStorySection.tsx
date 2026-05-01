import { forwardRef, type Ref } from "react";
import type { LocalWriterStatus } from "../lib/localWriterStatus";
import type { GenerationProgress, RangePreset } from "../types";
import { ChapterJournalActions } from "./ChapterJournalActions";
import { ChapterScopeComposer } from "./ChapterScopeComposer";

type Props = {
  preset: RangePreset;
  onPresetChange: (value: RangePreset) => void;
  customFrom: string;
  customTo: string;
  onCustomFromChange: (value: string) => void;
  onCustomToChange: (value: string) => void;
  loading: boolean;
  onPrimaryAction: () => void;
  progress?: GenerationProgress | null;
  onOpenSetup: () => void;
  onOpenPastChapters?: () => void;
  showPastChaptersLink?: boolean;
  onCopy: () => void;
  onExportMarkdown: () => void;
  onToggleRaw: () => void;
  rawOpen: boolean;
  onToggleFocusMode: () => void;
  focusMode: boolean;
  onRegenerate: () => void;
  localWriterStatus?: LocalWriterStatus;
  onRetryLocalWriter?: () => void;
};

export const ContinueStorySection = forwardRef<HTMLElement | null, Props>(
  function ContinueStorySection(
    {
      preset,
      onPresetChange,
      customFrom,
      customTo,
      onCustomFromChange,
      onCustomToChange,
      loading,
      onPrimaryAction,
      progress = null,
      onOpenSetup,
      onOpenPastChapters,
      showPastChaptersLink,
      onCopy,
      onExportMarkdown,
      onToggleRaw,
      rawOpen,
      onToggleFocusMode,
      focusMode,
      onRegenerate,
      localWriterStatus,
      onRetryLocalWriter,
    },
    ref,
  ) {
    return (
      <section
        ref={ref as Ref<HTMLElement>}
        id="continue-story-section"
        className="mt-14 scroll-mt-8 rounded-3xl border border-parchment-200/55 bg-gradient-to-b from-parchment-50/90 to-parchment-100/55 px-6 py-10 shadow-[inset_0_1px_0_rgba(255,255,255,.55),0_12px_40px_-28px_rgba(31,26,20,.08)] sm:px-8 sm:py-11"
      >
        <h3 className="text-center font-serif text-xl font-semibold tracking-tight text-ink-900 sm:text-[1.35rem]">
          Continue your story
        </h3>
        <p className="mx-auto mt-2 max-w-md text-center font-sans text-sm leading-relaxed text-ink-500">
          Choose another window of work and write the next chapter.
        </p>

        <div className="mt-8">
          <ChapterScopeComposer
            mode="continuation"
            preset={preset}
            onPresetChange={onPresetChange}
            customFrom={customFrom}
            customTo={customTo}
            onCustomFromChange={onCustomFromChange}
            onCustomToChange={onCustomToChange}
            loading={loading}
            onPrimaryAction={onPrimaryAction}
            progress={progress}
            onOpenSetup={onOpenSetup}
            onOpenPastChapters={onOpenPastChapters}
            showPastChaptersLink={showPastChaptersLink}
            localWriterStatus={localWriterStatus}
            onRetryLocalWriter={onRetryLocalWriter}
          />
        </div>

        <ChapterJournalActions
          loading={loading}
          onCopy={onCopy}
          onExport={onExportMarkdown}
          onToggleRaw={onToggleRaw}
          rawOpen={rawOpen}
          onToggleFocus={onToggleFocusMode}
          focusMode={focusMode}
          onRegenerate={onRegenerate}
          onOpenPastChapters={onOpenPastChapters}
          showPastChaptersLink={showPastChaptersLink}
        />
      </section>
    );
  },
);
