import { motion } from "framer-motion";
import { AnimatePresence } from "./ui/AnimatePresence";
import { useEffect, useRef, useState } from "react";
import type { RangePreset } from "../types";

type Props = {
  preset: RangePreset;
  onPresetChange: (value: RangePreset) => void;
  customFrom: string;
  customTo: string;
  onCustomFromChange: (value: string) => void;
  onCustomToChange: (value: string) => void;
};

const options: { label: string; value: RangePreset }[] = [
  { label: "This Week", value: "weekly" },
  { label: "This Month", value: "monthly" },
  { label: "Year to Date", value: "ytd" },
  { label: "Custom", value: "custom" },
];

export function TimeRangeTabs({
  preset,
  onPresetChange,
  customFrom,
  customTo,
  onCustomFromChange,
  onCustomToChange,
}: Props) {
  const [popoverOpen, setPopoverOpen] = useState(false);
  const wrapRef = useRef<HTMLDivElement>(null);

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

  return (
    <div ref={wrapRef} className="relative flex flex-col gap-3">
      <div className="inline-flex flex-wrap items-center gap-1 rounded-full border border-parchment-200 bg-parchment-100/80 p-1 shadow-inner">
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
                layoutId="rangePill"
                className="absolute inset-0 rounded-full bg-parchment-50 shadow-paper ring-1 ring-parchment-200/80"
                transition={{ type: "spring", stiffness: 400, damping: 32 }}
              />
            )}
            <span className="relative z-10">{opt.label}</span>
          </motion.button>
        ))}
      </div>

      <AnimatePresence>
        {(preset === "custom" && popoverOpen) && (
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
              id="katha-custom-from"
              type="date"
              value={customFrom}
              onChange={(e) => onCustomFromChange(e.target.value)}
              className="rounded-xl border border-parchment-200 bg-parchment-50 px-3 py-2 text-sm text-ink-700 shadow-sm outline-none ring-accent-500/30 focus:ring-2"
            />
            <span className="text-sm text-ink-400">to</span>
            <label className="sr-only" htmlFor="katha-custom-to">
              To date
            </label>
            <input
              id="katha-custom-to"
              type="date"
              value={customTo}
              onChange={(e) => onCustomToChange(e.target.value)}
              className="rounded-xl border border-parchment-200 bg-parchment-50 px-3 py-2 text-sm text-ink-700 shadow-sm outline-none ring-accent-500/30 focus:ring-2"
            />
          </motion.div>
        )}
      </AnimatePresence>
    </div>
  );
}
