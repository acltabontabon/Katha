import { motion, useReducedMotion } from "framer-motion";
import { Sparkles } from "lucide-react";
import { forwardRef, useEffect, useImperativeHandle, useRef, useState } from "react";
import { useGenerationPhaseDisplay } from "../hooks/useGenerationPhaseDisplay";
import { useSourceProvider } from "../hooks/useSourceProvider";
import { formatNarrativeCustomPill, rangePhraseForCta } from "../lib/rangeCtaLabel";
import { generationProgressBarPercent } from "../lib/generationPhaseCopy";
import type { LocalWriterStatus } from "../lib/localWriterStatus";
import type { GenerationProgress, RangePreset } from "../types";
import { LocalWriterStatusDot } from "./LocalWriterStatusDot";
import { NarrativeDateRangePopover } from "./NarrativeDateRangePopover";
import { GenerationPhaseCopy } from "./GenerationPhaseCopy";

export type ChapterScopeComposerHandle = {
  openNextEmptyPicker: () => void;
};

export type ChapterScopeMode = "empty" | "continuation";

type Props = {
  mode: ChapterScopeMode;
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
  /** True when no backend progress events yet (matches main column shimmer). */
  generationIndeterminate?: boolean;
  /** Calmer, smaller presentation for the chapter continuation block only. */
  compactVisualTone?: "default" | "journal";
  /** Align continuation controls with the reading column instead of centered. */
  compactAlign?: "center" | "start";
};

const segments: { value: RangePreset; label: string }[] = [
  { value: "weekly", label: "this week" },
  { value: "monthly", label: "this month" },
  { value: "ytd", label: "this year" },
  { value: "custom", label: "custom range" },
];

export const ChapterScopeComposer = forwardRef<ChapterScopeComposerHandle, Props>(
  function ChapterScopeComposer(
    {
      mode,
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
      showPastChaptersLink = false,
      localWriterStatus,
      onRetryLocalWriter,
      generationIndeterminate = false,
      compactVisualTone = "default",
      compactAlign = "center",
    },
    ref,
  ) {
    const compact = mode === "continuation";
    const journalTone = compact && compactVisualTone === "journal";
    const alignStart = compact && journalTone && compactAlign === "start";
    const { activityLabel } = useSourceProvider();
    const [calendarOpen, setCalendarOpen] = useState(false);
    const pillRef = useRef<HTMLButtonElement>(null);

    useEffect(() => {
      if (preset !== "custom") setCalendarOpen(false);
    }, [preset]);

    useImperativeHandle(
      ref,
      () => ({
        openNextEmptyPicker: () => {
          if (preset !== "custom") return;
          setCalendarOpen(true);
        },
      }),
      [preset],
    );

    const rangePhrase = rangePhraseForCta(preset, customFrom, customTo);
    const ctaLabel = loading
      ? "Writing..."
      : journalTone
        ? "Reveal chapter"
        : `Generate Katha for ${rangePhrase}`;
    const ctaTitle = journalTone && !loading ? `For ${rangePhrase}` : undefined;
    const ctaAriaLabel = journalTone && !loading ? `Reveal chapter for ${rangePhrase}` : undefined;
    const prefersReducedMotion = useReducedMotion();
    const emptyLoadingPhase = useGenerationPhaseDisplay({
      active: mode === "empty" && loading,
      preset,
      customFrom,
      customTo,
      progress: progress ?? null,
    });
    const loadPct = generationProgressBarPercent(progress?.progress ?? 0, emptyLoadingPhase.phaseIndex);
    const loadShimmer = generationIndeterminate || loadPct < 8;

    const handlePrimaryClick = () => {
      if (loading) return;
      if (preset === "custom" && (!customFrom || !customTo)) {
        setCalendarOpen(true);
        return;
      }
      void onPrimaryAction();
    };

    const linkClass =
      "border-0 bg-transparent p-0 font-medium text-ink-500 underline decoration-parchment-300/90 underline-offset-[3px] transition-colors duration-150 ease-out hover:text-ink-700 hover:decoration-parchment-400/80";

    const labelClass = compact
      ? journalTone
        ? `w-full font-sans text-[10px] font-normal uppercase tracking-[0.08em] text-ink-400 ${alignStart ? "text-left" : "text-center"}`
        : "w-full font-sans text-[11px] font-normal leading-snug text-ink-500/[0.68]"
      : "w-full font-sans text-[13px] font-normal leading-snug text-ink-500/[0.68] sm:text-sm";

    const selectorClass = compact
      ? `mt-1.5 w-full font-sans text-sm leading-snug tracking-tight text-ink-500 ${alignStart ? "text-left" : ""}`
      : "mt-2 w-full font-sans text-[15px] leading-snug tracking-tight text-ink-500 sm:text-base sm:leading-snug";

    const pillWrapClass = compact ? "relative mt-2.5 inline-block max-w-full" : "relative mt-3 inline-block max-w-full";
    const pillBtnClass = compact
      ? `rounded-lg border border-parchment-200/55 bg-parchment-100/50 px-3 py-2 font-sans text-xs tabular-nums text-ink-700 shadow-[inset_0_1px_0_rgba(255,255,255,.45)] transition-[background-color,box-shadow] duration-200 ease-out hover:bg-parchment-100/85 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-accent-500/35 focus-visible:ring-offset-2 focus-visible:ring-offset-parchment-50 ${
          calendarOpen
            ? "ring-2 ring-parchment-300/55 ring-offset-1 ring-offset-[#faf7f0]"
            : "ring-1 ring-parchment-200/30 hover:ring-parchment-200/45"
        }`
      : `rounded-xl border border-parchment-200/55 bg-parchment-100/50 px-4 py-2.5 font-sans text-sm tabular-nums text-ink-700 shadow-[inset_0_1px_0_rgba(255,255,255,.45)] transition-[background-color,box-shadow] duration-200 ease-out hover:bg-parchment-100/85 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-accent-500/35 focus-visible:ring-offset-2 focus-visible:ring-offset-parchment-50 ${
          calendarOpen
            ? "ring-2 ring-parchment-300/55 ring-offset-2 ring-offset-[#faf7f0]"
            : "ring-1 ring-parchment-200/30 hover:ring-parchment-200/45"
        }`;

    const ctaClass = compact
      ? journalTone
        ? "group mt-0 inline-flex max-w-full min-w-0 items-center justify-center gap-1.5 rounded-md border border-accent-700/20 bg-accent-600 px-4 py-2 font-serif text-[0.8125rem] font-medium tracking-[0.04em] text-white shadow-[inset_0_1px_0_rgba(255,255,255,.14),0_2px_12px_-8px_rgba(180,87,31,.38)] transition-[box-shadow,opacity] duration-200 ease-out hover:shadow-[inset_0_1px_0_rgba(255,255,255,.16),0_3px_16px_-8px_rgba(180,87,31,.42)] active:opacity-95 disabled:pointer-events-none disabled:opacity-60"
        : "group mt-7 inline-flex max-w-full min-w-0 items-center gap-2 rounded-xl bg-accent-600 px-5 py-2.5 text-sm font-semibold text-white shadow-[0_1px_0_rgba(255,255,255,.18)_inset,0_4px_18px_-10px_rgba(180,87,31,.38)] transition-[transform,box-shadow,opacity] duration-200 ease-out hover:shadow-[0_1px_0_rgba(255,255,255,.2)_inset,0_8px_26px_-12px_rgba(180,87,31,.42)] active:scale-[0.99] disabled:pointer-events-none disabled:opacity-60 sm:mt-8"
      : "group mt-10 inline-flex max-w-full min-w-0 items-center gap-2.5 rounded-2xl bg-accent-600 px-6 py-3.5 text-base font-semibold text-white shadow-[0_1px_0_rgba(255,255,255,.2)_inset,0_6px_22px_-8px_rgba(180,87,31,.42)] transition-[transform,box-shadow,opacity] duration-200 ease-out hover:scale-[1.02] hover:shadow-[0_1px_0_rgba(255,255,255,.22)_inset,0_14px_36px_-12px_rgba(180,87,31,.48)] active:scale-[0.99] disabled:pointer-events-none disabled:opacity-60 disabled:hover:scale-100 sm:mt-11 sm:px-8";

    const iconClass = compact
      ? `h-4 w-4 shrink-0 transition-[transform,opacity] duration-200 ease-out group-hover:-translate-y-px group-hover:opacity-90 ${loading ? "animate-pulse" : ""}`
      : `h-5 w-5 shrink-0 transition-[transform,opacity] duration-200 ease-out group-hover:-translate-y-px group-hover:opacity-90 ${loading ? "animate-pulse" : ""}`;

    const helperClass = compact
      ? journalTone
        ? "mt-3 max-w-md font-sans text-[10px] leading-relaxed tracking-wide text-ink-500/80"
        : "mt-4 max-w-md font-sans text-[11px] leading-relaxed text-ink-500/90"
      : "mt-5 max-w-md font-sans text-xs leading-relaxed text-ink-500/95";

    const rangeAndCtaBlock =
      journalTone && compact ? (
        <div className="mt-2 flex w-full max-w-xl flex-col gap-3">
          <div className="min-w-0 space-y-2">
            <div className={selectorClass}>
              <span
                className={`inline-flex flex-wrap items-center gap-y-1 ${alignStart ? "justify-start" : "justify-center"} sm:justify-start`}
              >
                {segments.map((seg, i) => (
                  <span key={seg.value}>
                    {i > 0 ? (
                      <span
                        className="mx-2 select-none font-normal text-ink-400/75"
                        aria-hidden
                      >
                        ·
                      </span>
                    ) : null}
                    <button
                      type="button"
                      onClick={() => onPresetChange(seg.value)}
                      className={`border-0 bg-transparent p-0 transition-colors duration-150 ease-out focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-accent-500/35 focus-visible:ring-offset-2 focus-visible:ring-offset-parchment-50/0 ${
                        preset === seg.value
                          ? "font-medium text-ink-800"
                          : "font-normal text-ink-400 hover:text-ink-600"
                      }`}
                    >
                      {seg.label}
                    </button>
                  </span>
                ))}
              </span>
            </div>

            {preset === "custom" ? (
              <div className={`${pillWrapClass} ${calendarOpen ? "z-[100]" : ""}`}>
                <button
                  ref={pillRef}
                  type="button"
                  onClick={() => setCalendarOpen(true)}
                  className={pillBtnClass}
                >
                  {formatNarrativeCustomPill(customFrom, customTo)}
                </button>
                <NarrativeDateRangePopover
                  anchorRef={pillRef}
                  open={calendarOpen}
                  onClose={() => setCalendarOpen(false)}
                  fromISO={customFrom}
                  toISO={customTo}
                  onApply={(from, to) => {
                    onCustomFromChange(from);
                    onCustomToChange(to);
                  }}
                />
              </div>
            ) : null}
          </div>
          <div className="w-full shrink-0 pt-0.5 sm:w-auto sm:self-start">
            <button
              type="button"
              disabled={loading}
              onClick={handlePrimaryClick}
              className={`${ctaClass} !mt-0 w-full justify-center sm:w-auto`}
              title={ctaTitle}
              aria-label={ctaAriaLabel ?? undefined}
            >
              {!journalTone ? (
                <Sparkles className={iconClass} strokeWidth={2} aria-hidden />
              ) : null}
              <span className="min-w-0 text-balance">{ctaLabel}</span>
            </button>
          </div>
        </div>
      ) : (
        <>
          <div className={selectorClass}>
            <span
              className={`inline-flex flex-wrap items-center gap-y-1 ${alignStart ? "justify-start" : "justify-center"}`}
            >
              {segments.map((seg, i) => (
                <span key={seg.value}>
                  {i > 0 ? (
                    <span
                      className="mx-2 select-none font-normal text-ink-400/75"
                      aria-hidden
                    >
                      ·
                    </span>
                  ) : null}
                  <button
                    type="button"
                    onClick={() => onPresetChange(seg.value)}
                    className={`border-0 bg-transparent p-0 transition-colors duration-150 ease-out focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-accent-500/35 focus-visible:ring-offset-2 focus-visible:ring-offset-parchment-50/0 ${
                      preset === seg.value
                        ? "font-medium text-ink-800"
                        : "font-normal text-ink-400 hover:text-ink-600"
                    }`}
                  >
                    {seg.label}
                  </button>
                </span>
              ))}
            </span>
          </div>

          {preset === "custom" ? (
            compact ? (
              <div className={`${pillWrapClass} ${calendarOpen ? "z-[100]" : ""}`}>
                <button
                  ref={pillRef}
                  type="button"
                  onClick={() => setCalendarOpen(true)}
                  className={pillBtnClass}
                >
                  {formatNarrativeCustomPill(customFrom, customTo)}
                </button>
                <NarrativeDateRangePopover
                  anchorRef={pillRef}
                  open={calendarOpen}
                  onClose={() => setCalendarOpen(false)}
                  fromISO={customFrom}
                  toISO={customTo}
                  onApply={(from, to) => {
                    onCustomFromChange(from);
                    onCustomToChange(to);
                  }}
                />
              </div>
            ) : (
              <motion.div
                initial={{ opacity: 0, height: 0 }}
                animate={{ opacity: 1, height: "auto" }}
                transition={{ duration: 0.22, ease: "easeOut" }}
                className={`${pillWrapClass} ${calendarOpen ? "z-[100]" : ""}`}
              >
                <button
                  ref={pillRef}
                  type="button"
                  onClick={() => setCalendarOpen(true)}
                  className={pillBtnClass}
                >
                  {formatNarrativeCustomPill(customFrom, customTo)}
                </button>
                <NarrativeDateRangePopover
                  anchorRef={pillRef}
                  open={calendarOpen}
                  onClose={() => setCalendarOpen(false)}
                  fromISO={customFrom}
                  toISO={customTo}
                  onApply={(from, to) => {
                    onCustomFromChange(from);
                    onCustomToChange(to);
                  }}
                />
              </motion.div>
            )
          ) : null}

          <button
            type="button"
            disabled={loading}
            onClick={handlePrimaryClick}
            className={ctaClass}
            title={ctaTitle}
            aria-label={ctaAriaLabel ?? undefined}
          >
            {!journalTone ? (
              <Sparkles className={iconClass} strokeWidth={2} aria-hidden />
            ) : null}
            <span className="min-w-0 text-balance">{ctaLabel}</span>
          </button>
        </>
      );

    return (
      <div
        className={`w-full ${alignStart ? "max-w-xl text-left" : `mx-auto text-center ${compact ? (journalTone ? "max-w-xl" : "max-w-md") : "max-w-lg"}`}`}
      >
        <div className={`flex flex-col ${alignStart ? "items-start" : "items-center"}`}>
          <p className={labelClass}>
            {journalTone && compact ? "Gather another span of work" : "Tell a story about"}
          </p>

          {rangeAndCtaBlock}

          {mode === "empty" && loading ? (
            <>
              <div className="mt-5 w-full max-w-sm">
                <GenerationPhaseCopy
                  active={loading}
                  preset={preset}
                  customFrom={customFrom}
                  customTo={customTo}
                  progress={progress ?? null}
                  variant="compact"
                  showDots={false}
                  showCompletedSteps={false}
                  phaseSnapshot={emptyLoadingPhase}
                />
              </div>
              <motion.div
                initial={{ opacity: 0, height: 0 }}
                animate={{ opacity: 1, height: "auto" }}
                transition={{ duration: 0.2, ease: "easeOut" }}
                className="mt-5 w-full max-w-sm"
              >
                <div className="relative h-1 w-full overflow-hidden rounded-full bg-parchment-200/60">
                  <motion.div
                    className="absolute inset-y-0 left-0 rounded-full bg-accent-500/75"
                    initial={false}
                    animate={{ width: `${loadPct}%` }}
                    transition={{
                      duration: prefersReducedMotion ? 0 : 0.45,
                      ease: [0.22, 1, 0.36, 1],
                    }}
                  />
                  {!prefersReducedMotion && loadShimmer ? (
                    <motion.div
                      className="pointer-events-none absolute inset-y-0 left-0 w-[45%] rounded-full bg-gradient-to-r from-transparent via-accent-400/45 to-transparent"
                      animate={{ x: ["-40%", "140%"] }}
                      transition={{ duration: 1.55, repeat: Infinity, ease: "easeInOut" }}
                    />
                  ) : null}
                </div>
              </motion.div>
            </>
          ) : (
            <>
              <p className={helperClass}>
                {compact
                  ? `Uses your ${activityLabel} activity for the period you choose.`
                  : (
                    <>
                      Uses your {activityLabel} activity for the period you choose
                      {showPastChaptersLink && onOpenPastChapters ? (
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
                    </>
                  )}
              </p>
              {localWriterStatus ? (
                <div className={`mt-2 flex ${alignStart ? "justify-start" : "justify-center"}`}>
                  <LocalWriterStatusDot
                    status={localWriterStatus}
                    onRetry={onRetryLocalWriter}
                    onOpenSetup={onOpenSetup}
                    showActions={!compact}
                  />
                </div>
              ) : null}
            </>
          )}
        </div>
      </div>
    );
  },
);
