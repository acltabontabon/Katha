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
        className="mt-8 w-full scroll-mt-8 sm:mt-10"
      >
        <div className="w-full text-left">
          <KathaArchiveDivider className="mb-5 sm:mb-6" />
          <h3 className="font-serif text-[1.375rem] font-medium leading-snug tracking-tight text-ink-900 sm:text-[1.5rem]">
            Open another chapter
          </h3>
          <p className="mt-2.5 max-w-[32rem] font-serif text-[0.9375rem] leading-relaxed text-ink-700/85 sm:mt-3 sm:text-[1rem]">
            Choose the stretch of work you want Katha to turn into story.
          </p>
          <div className="mt-7 sm:mt-8">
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
        </div>
      </footer>
    );
  },
);
