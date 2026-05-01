import { motion, useReducedMotion } from "framer-motion";
import { Sparkles } from "lucide-react";
import { forwardRef, useEffect, useImperativeHandle, useRef, useState } from "react";
import { formatNarrativeCustomPill, rangePhraseForCta } from "../lib/rangeCtaLabel";
import type { GenerationProgress, RangePreset, WritingTone } from "../types";
import { NarrativeDateRangePopover } from "./NarrativeDateRangePopover";
import { ProgressAwareLoadingCopy } from "./ProgressAwareLoadingCopy";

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
  writingTone: WritingTone;
  onWritingToneChange: (value: WritingTone) => void;
};

const toneSegments: { value: WritingTone; label: string }[] = [
  { value: "clear", label: "Clear" },
  { value: "reflective", label: "Reflective" },
  { value: "casual", label: "Casual" },
  { value: "playful", label: "Playful" },
];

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
      writingTone,
      onWritingToneChange,
    },
    ref,
  ) {
    const compact = mode === "continuation";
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
    const ctaLabel = loading ? "Writing..." : `Generate Katha for ${rangePhrase}`;
    const prefersReducedMotion = useReducedMotion();
    const loadPct = Math.min(100, Math.max(0, progress?.progress ?? 0));
    const loadShimmer = loadPct < 8;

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
      ? "w-full font-sans text-[11px] font-normal leading-snug text-ink-500/[0.68]"
      : "w-full font-sans text-[13px] font-normal leading-snug text-ink-500/[0.68] sm:text-sm";

    const selectorClass = compact
      ? "mt-1.5 w-full font-sans text-sm leading-snug tracking-tight text-ink-500"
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
      ? "group mt-7 inline-flex max-w-full min-w-0 items-center gap-2 rounded-xl bg-accent-600 px-5 py-2.5 text-sm font-semibold text-white shadow-[0_1px_0_rgba(255,255,255,.2)_inset,0_6px_20px_-8px_rgba(180,87,31,.4)] transition-[transform,box-shadow,opacity] duration-200 ease-out hover:scale-[1.02] hover:shadow-[0_1px_0_rgba(255,255,255,.22)_inset,0_12px_32px_-12px_rgba(180,87,31,.45)] active:scale-[0.99] disabled:pointer-events-none disabled:opacity-60 disabled:hover:scale-100 sm:mt-8"
      : "group mt-10 inline-flex max-w-full min-w-0 items-center gap-2.5 rounded-2xl bg-accent-600 px-6 py-3.5 text-base font-semibold text-white shadow-[0_1px_0_rgba(255,255,255,.2)_inset,0_6px_22px_-8px_rgba(180,87,31,.42)] transition-[transform,box-shadow,opacity] duration-200 ease-out hover:scale-[1.02] hover:shadow-[0_1px_0_rgba(255,255,255,.22)_inset,0_14px_36px_-12px_rgba(180,87,31,.48)] active:scale-[0.99] disabled:pointer-events-none disabled:opacity-60 disabled:hover:scale-100 sm:mt-11 sm:px-8";

    const iconClass = compact
      ? `h-4 w-4 shrink-0 transition-[transform,opacity] duration-200 ease-out group-hover:-translate-y-px group-hover:opacity-90 ${loading ? "animate-pulse" : ""}`
      : `h-5 w-5 shrink-0 transition-[transform,opacity] duration-200 ease-out group-hover:-translate-y-px group-hover:opacity-90 ${loading ? "animate-pulse" : ""}`;

    const helperClass = compact
      ? "mt-4 max-w-md font-sans text-[11px] leading-relaxed text-ink-500/90"
      : "mt-5 max-w-md font-sans text-xs leading-relaxed text-ink-500/95";

    return (
      <div className={`mx-auto w-full text-center ${compact ? "max-w-md" : "max-w-lg"}`}>
        <div className="flex flex-col items-center">
          <p className={labelClass}>Tell a story about</p>

          <div className={selectorClass}>
            <span className="inline-flex flex-wrap items-center justify-center gap-y-1">
              {segments.map((seg, i) => (
                <span key={seg.value}>
                  {i > 0 ? <span className="text-ink-300/90"> · </span> : null}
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

          <div
            className={
              compact
                ? "mt-6 w-full max-w-md text-center"
                : "mt-8 w-full max-w-lg text-center sm:mt-9"
            }
          >
            <p
              className={
                compact
                  ? "font-sans text-[11px] font-normal text-ink-500/[0.68]"
                  : "font-sans text-xs font-normal text-ink-500/[0.72] sm:text-sm"
              }
            >
              Writing tone
            </p>
            <div
              className={
                compact
                  ? "mt-1.5 inline-flex flex-wrap items-center justify-center gap-x-1 gap-y-1"
                  : "mt-2 inline-flex flex-wrap items-center justify-center gap-x-1.5 gap-y-1.5"
              }
            >
              {toneSegments.map((seg, i) => (
                <span key={seg.value}>
                  {i > 0 ? <span className="text-ink-300/80">·</span> : null}{" "}
                  <button
                    type="button"
                    disabled={loading}
                    onClick={() => onWritingToneChange(seg.value)}
                    className={`border-0 bg-transparent p-0 transition-colors duration-150 ease-out focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-accent-500/35 focus-visible:ring-offset-2 focus-visible:ring-offset-parchment-50/0 disabled:opacity-50 ${
                      writingTone === seg.value
                        ? "font-medium text-ink-800"
                        : "font-normal text-ink-400 hover:text-ink-600"
                    }`}
                  >
                    {seg.label}
                  </button>
                </span>
              ))}
            </div>
          </div>

          <button
            type="button"
            disabled={loading}
            onClick={handlePrimaryClick}
            className={ctaClass}
          >
            <Sparkles className={iconClass} strokeWidth={2} aria-hidden />
            <span className="min-w-0 text-balance">{ctaLabel}</span>
          </button>

          {mode === "empty" && loading ? (
            <>
              <div className="mt-5 w-full max-w-sm">
                <ProgressAwareLoadingCopy progressPercent={loadPct} variant="compact" showDots={false} />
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
            <p className={helperClass}>
              Uses your GitHub activity for the period you choose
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
            </p>
          )}
        </div>
      </div>
    );
  },
);
