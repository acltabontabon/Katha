import { motion } from "framer-motion";
import { forwardRef, useEffect, useImperativeHandle, useRef, useState } from "react";
import { formatNarrativeCustomPill } from "../lib/rangeCtaLabel";
import type { RangePreset } from "../types";
import { NarrativeDateRangePopover } from "./NarrativeDateRangePopover";

export type StoryRangeNarrativeHandle = {
  /** Opens the custom date range calendar (native picker is not used in the hero). */
  openNextEmptyPicker: () => void;
};

type Props = {
  preset: RangePreset;
  onPresetChange: (value: RangePreset) => void;
  customFrom: string;
  customTo: string;
  onCustomFromChange: (value: string) => void;
  onCustomToChange: (value: string) => void;
};

const segments: { value: RangePreset; label: string }[] = [
  { value: "weekly", label: "this week" },
  { value: "monthly", label: "this month" },
  { value: "ytd", label: "this year" },
  { value: "custom", label: "custom range" },
];

export const StoryRangeNarrative = forwardRef<StoryRangeNarrativeHandle, Props>(
  function StoryRangeNarrative(
    {
      preset,
      onPresetChange,
      customFrom,
      customTo,
      onCustomFromChange,
      onCustomToChange,
    },
    ref,
  ) {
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

    return (
      <div className="mx-auto w-full max-w-lg">
        <div className="flex flex-col items-center text-center">
          <p className="w-full font-sans text-[13px] font-normal leading-snug text-ink-500/[0.68] sm:text-sm">
            Tell a story about
          </p>

          <div className="mt-2 w-full font-sans text-[15px] leading-snug tracking-tight text-ink-500 sm:text-base sm:leading-snug">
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
            <motion.div
              initial={{ opacity: 0, height: 0 }}
              animate={{ opacity: 1, height: "auto" }}
              transition={{ duration: 0.22, ease: "easeOut" }}
              className={`relative mt-3 inline-block max-w-full ${calendarOpen ? "z-[100]" : ""}`}
            >
              <button
                ref={pillRef}
                type="button"
                onClick={() => setCalendarOpen(true)}
                className={`rounded-xl border border-parchment-200/55 bg-parchment-100/50 px-4 py-2.5 font-sans text-sm tabular-nums text-ink-700 shadow-[inset_0_1px_0_rgba(255,255,255,.45)] transition-[background-color,box-shadow] duration-200 ease-out hover:bg-parchment-100/85 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-accent-500/35 focus-visible:ring-offset-2 focus-visible:ring-offset-parchment-50 ${
                  calendarOpen
                    ? "ring-2 ring-parchment-300/55 ring-offset-2 ring-offset-[#faf7f0]"
                    : "ring-1 ring-parchment-200/30 hover:ring-parchment-200/45"
                }`}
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
          ) : null}
        </div>
      </div>
    );
  },
);
