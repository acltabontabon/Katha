import { motion } from "framer-motion";
import { AnimatePresence } from "./ui/AnimatePresence";
import { forwardRef, useEffect, useImperativeHandle, useRef, useState } from "react";
import { openNativeDatePicker } from "../lib/openNativeDatePicker";
import type { RangePreset } from "../types";

export type TimeRangeTabsHandle = {
  /** Opens the custom-date popover and focuses the first missing field (or start). */
  openCustomRangeEditor: () => void;
};

type Props = {
  preset: RangePreset;
  onPresetChange: (value: RangePreset) => void;
  customFrom: string;
  customTo: string;
  onCustomFromChange: (value: string) => void;
  onCustomToChange: (value: string) => void;
};

const options: { label: string; value: RangePreset }[] = [
  { label: "This week", value: "weekly" },
  { label: "This month", value: "monthly" },
  { label: "This year", value: "ytd" },
  { label: "Custom range", value: "custom" },
];

export const TimeRangeTabs = forwardRef<TimeRangeTabsHandle, Props>(function TimeRangeTabs(
  { preset, onPresetChange, customFrom, customTo, onCustomFromChange, onCustomToChange },
  ref,
) {
  const [popoverOpen, setPopoverOpen] = useState(false);
  const wrapRef = useRef<HTMLDivElement>(null);
  const fromRef = useRef<HTMLInputElement>(null);
  const toRef = useRef<HTMLInputElement>(null);

  useEffect(() => {
    if (preset !== "custom") setPopoverOpen(false);
  }, [preset]);

  useEffect(() => {
    if (!popoverOpen) return;
    const onDoc = (e: MouseEvent) => {
      if (wrapRef.current && !wrapRef.current.contains(e.target as Node)) {
        setPopoverOpen(false);
      }
    };
    document.addEventListener("mousedown", onDoc);
    return () => document.removeEventListener("mousedown", onDoc);
  }, [popoverOpen]);

  useImperativeHandle(
    ref,
    () => ({
      openCustomRangeEditor: () => {
        if (preset !== "custom") return;
        setPopoverOpen(true);
        window.setTimeout(() => {
          if (!customFrom) openNativeDatePicker(fromRef.current);
          else if (!customTo) openNativeDatePicker(toRef.current);
          else openNativeDatePicker(fromRef.current);
        }, 120);
      },
    }),
    [preset, customFrom, customTo],
  );

  return (
    <div ref={wrapRef} className="relative flex flex-col gap-4">
      <div className="inline-flex flex-wrap items-center gap-0.5 rounded-full border border-parchment-200/60 bg-parchment-100/50 p-0.5">
        {options.map((opt) => (
          <motion.button
            key={opt.value}
            type="button"
            onClick={() => {
              onPresetChange(opt.value);
              if (opt.value === "custom") setPopoverOpen(true);
            }}
            whileHover={{ y: -1 }}
            whileTap={{ scale: 0.98 }}
            className="relative rounded-full px-3.5 py-2 text-sm font-medium text-ink-600 transition-colors hover:text-ink-900"
          >
            {preset === opt.value && (
              <motion.span
                layoutId="rangePillToolbar"
                className="absolute inset-0 rounded-full bg-parchment-50/95 ring-1 ring-parchment-200/50"
                transition={{ type: "spring", stiffness: 400, damping: 32 }}
              />
            )}
            <span className="relative z-10">{opt.label}</span>
          </motion.button>
        ))}
      </div>

      <AnimatePresence>
        {preset === "custom" && popoverOpen ? (
          <motion.div
            initial={{ opacity: 0, y: -6 }}
            animate={{ opacity: 1, y: 0 }}
            exit={{ opacity: 0, y: -6 }}
            transition={{ duration: 0.2 }}
            className="absolute left-0 top-full z-20 mt-2 flex flex-wrap items-center gap-2 rounded-2xl border border-parchment-200 bg-parchment-50 p-4 shadow-paper"
          >
            <label className="sr-only" htmlFor="katha-custom-from">
              From date
            </label>
            <input
              ref={fromRef}
              id="katha-custom-from"
              type="date"
              value={customFrom}
              onChange={(e) => onCustomFromChange(e.target.value)}
              className="rounded-xl border border-parchment-200/80 bg-parchment-50/90 px-3 py-2 text-sm text-ink-700 shadow-sm outline-none ring-accent-500/25 focus:ring-2"
            />
            <span className="text-sm text-ink-400">to</span>
            <label className="sr-only" htmlFor="katha-custom-to">
              To date
            </label>
            <input
              ref={toRef}
              id="katha-custom-to"
              type="date"
              value={customTo}
              onChange={(e) => onCustomToChange(e.target.value)}
              className="rounded-xl border border-parchment-200/80 bg-parchment-50/90 px-3 py-2 text-sm text-ink-700 shadow-sm outline-none ring-accent-500/25 focus:ring-2"
            />
          </motion.div>
        ) : null}
      </AnimatePresence>
    </div>
  );
});
