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
  /** Hero: narrative framing + softer control; inline custom dates. Toolbar: compact + popover for custom. */
  variant?: "toolbar" | "hero";
};

const options: { label: string; value: RangePreset }[] = [
  { label: "This week", value: "weekly" },
  { label: "This month", value: "monthly" },
  { label: "This year", value: "ytd" },
  { label: "Custom range", value: "custom" },
];

export function TimeRangeTabs({
  preset,
  onPresetChange,
  customFrom,
  customTo,
  onCustomFromChange,
  onCustomToChange,
  variant = "toolbar",
}: Props) {
  const [popoverOpen, setPopoverOpen] = useState(false);
  const wrapRef = useRef<HTMLDivElement>(null);

  const isHero = variant === "hero";

  useEffect(() => {
    if (preset !== "custom" || isHero) setPopoverOpen(false);
  }, [preset, isHero]);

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

  const layoutId = isHero ? "rangePillHero" : "rangePillToolbar";

  const customFields = (
    <>
      <label className="sr-only" htmlFor={isHero ? "katha-hero-custom-from" : "katha-custom-from"}>
        From date
      </label>
      <input
        id={isHero ? "katha-hero-custom-from" : "katha-custom-from"}
        type="date"
        value={customFrom}
        onChange={(e) => onCustomFromChange(e.target.value)}
        className="rounded-xl border border-parchment-200/80 bg-parchment-50/90 px-3 py-2 text-sm text-ink-700 shadow-sm outline-none ring-accent-500/25 focus:ring-2"
      />
      <span className="text-sm text-ink-400">to</span>
      <label className="sr-only" htmlFor={isHero ? "katha-hero-custom-to" : "katha-custom-to"}>
        To date
      </label>
      <input
        id={isHero ? "katha-hero-custom-to" : "katha-custom-to"}
        type="date"
        value={customTo}
        onChange={(e) => onCustomToChange(e.target.value)}
        className="rounded-xl border border-parchment-200/80 bg-parchment-50/90 px-3 py-2 text-sm text-ink-700 shadow-sm outline-none ring-accent-500/25 focus:ring-2"
      />
    </>
  );

  return (
    <div ref={wrapRef} className={`relative flex flex-col ${isHero ? "gap-0" : "gap-4"}`}>
      {isHero ? (
        <p className="mb-2.5 text-left text-sm font-medium text-ink-500">Tell a story about:</p>
      ) : null}
      <div
        className={
          isHero
            ? "inline-flex max-w-full flex-wrap items-center gap-0.5 rounded-xl bg-parchment-200/25 p-1 ring-1 ring-parchment-200/35"
            : "inline-flex flex-wrap items-center gap-0.5 rounded-full border border-parchment-200/60 bg-parchment-100/50 p-0.5"
        }
      >
        {options.map((opt) => (
          <motion.button
            key={opt.value}
            type="button"
            onClick={() => {
              onPresetChange(opt.value);
              if (opt.value === "custom" && !isHero) setPopoverOpen(true);
            }}
            whileHover={{ y: isHero ? 0 : -1 }}
            whileTap={{ scale: 0.98 }}
            className={
              isHero
                ? "relative rounded-lg px-3 py-1.5 text-xs font-medium text-ink-500 transition-colors hover:text-ink-700 sm:text-[13px]"
                : "relative rounded-full px-3.5 py-2 text-sm font-medium text-ink-600 transition-colors hover:text-ink-900"
            }
          >
            {preset === opt.value && (
              <motion.span
                layoutId={layoutId}
                className={
                  isHero
                    ? "absolute inset-0 rounded-lg bg-parchment-50/90 shadow-sm ring-1 ring-parchment-200/40"
                    : "absolute inset-0 rounded-full bg-parchment-50/95 ring-1 ring-parchment-200/50"
                }
                transition={{ type: "spring", stiffness: 400, damping: 32 }}
              />
            )}
            <span className="relative z-10">{opt.label}</span>
          </motion.button>
        ))}
      </div>

      {isHero && preset === "custom" ? (
        <motion.div
          initial={{ opacity: 0, height: 0 }}
          animate={{ opacity: 1, height: "auto" }}
          transition={{ duration: 0.22 }}
          className="mt-3 flex flex-wrap items-center justify-start gap-2"
        >
          {customFields}
        </motion.div>
      ) : null}

      <AnimatePresence>
        {!isHero && preset === "custom" && popoverOpen ? (
          <motion.div
            initial={{ opacity: 0, y: -6 }}
            animate={{ opacity: 1, y: 0 }}
            exit={{ opacity: 0, y: -6 }}
            transition={{ duration: 0.2 }}
            className="absolute left-0 top-full z-20 mt-2 flex flex-wrap items-center gap-2 rounded-2xl border border-parchment-200 bg-parchment-50 p-4 shadow-paper"
          >
            {customFields}
          </motion.div>
        ) : null}
      </AnimatePresence>
    </div>
  );
}
