import { forwardRef, type Ref } from "react";
import type { LocalWriterStatus } from "../lib/localWriterStatus";
import type { GenerationProgress, RangePreset } from "../types";
import { ChapterScopeComposer } from "./ChapterScopeComposer";
import { KathaArchiveDivider } from "./KathaArchiveDivider";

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
  localWriterStatus?: LocalWriterStatus;
  onRetryLocalWriter?: () => void;
  generationIndeterminate?: boolean;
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
      localWriterStatus,
      onRetryLocalWriter,
      generationIndeterminate = false,
    },
    ref,
  ) {
    return (
      <footer
        ref={ref as Ref<HTMLElement>}
        id="continue-story-section"
        className="mt-5 w-full max-w-3xl scroll-mt-8 text-left sm:mt-6"
      >
        <KathaArchiveDivider className="mb-5 sm:mb-6" />
        <p className="mb-2 text-[10px] font-semibold uppercase tracking-[0.2em] text-ink-400/90">
          When you are ready
        </p>
        <h3 className="font-serif text-[1.05rem] font-medium tracking-tight text-ink-900 sm:text-[1.15rem]">
          Open another chapter
        </h3>
        <p className="mt-1.5 max-w-prose font-sans text-[11px] leading-relaxed text-ink-500 sm:text-xs">
          Choose another span of work and let Katha shape it into the next chapter.
        </p>

        <div className="mt-4 sm:mt-5">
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
            generationIndeterminate={generationIndeterminate}
            compactVisualTone="journal"
            compactAlign="start"
          />
        </div>
      </footer>
    );
  },
);
