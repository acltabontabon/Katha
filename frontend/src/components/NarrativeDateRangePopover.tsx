import {
  addMonths,
  eachDayOfInterval,
  endOfMonth,
  endOfWeek,
  format,
  isBefore,
  isSameDay,
  isSameMonth,
  isValid,
  parseISO,
  startOfDay,
  startOfMonth,
  startOfWeek,
  subMonths,
} from "date-fns";
import { motion } from "framer-motion";
import { ChevronLeft, ChevronRight } from "lucide-react";
import { useCallback, useEffect, useMemo, useState } from "react";
import { AnimatePresence } from "./ui/AnimatePresence";

function parseISODateOnly(s: string): Date | null {
  if (!s) return null;
  const d = parseISO(`${s}T12:00:00`);
  return isValid(d) ? startOfDay(d) : null;
}

function toLocalISODate(d: Date): string {
  return format(startOfDay(d), "yyyy-MM-dd");
}

function normalizeOrder(a: Date, b: Date): [Date, Date] {
  const da = startOfDay(a);
  const db = startOfDay(b);
  return isBefore(da, db) ? [da, db] : [db, da];
}

function inInclusiveRange(day: Date, lo: Date, hi: Date): boolean {
  const d = startOfDay(day);
  const a = startOfDay(lo);
  const b = startOfDay(hi);
  return !isBefore(d, a) && !isBefore(b, d);
}

type Props = {
  open: boolean;
  onClose: () => void;
  fromISO: string;
  toISO: string;
  onApply: (fromISO: string, toISO: string) => void;
};

export function NarrativeDateRangePopover({ open, onClose, fromISO, toISO, onApply }: Props) {
  const [viewMonth, setViewMonth] = useState(() => startOfMonth(new Date()));
  const [selStart, setSelStart] = useState<Date | null>(null);
  const [selEnd, setSelEnd] = useState<Date | null>(null);
  const [hoverDay, setHoverDay] = useState<Date | null>(null);

  useEffect(() => {
    if (!open) return;
    const s = parseISODateOnly(fromISO);
    const e = parseISODateOnly(toISO);
    setSelStart(s);
    setSelEnd(e);
    setHoverDay(null);
    const anchor = s ?? e ?? new Date();
    setViewMonth(startOfMonth(anchor));
  }, [open, fromISO, toISO]);

  useEffect(() => {
    if (!open) return;
    const onKey = (ev: KeyboardEvent) => {
      if (ev.key === "Escape") onClose();
    };
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, [open, onClose]);

  const gridDays = useMemo(() => {
    const ms = startOfMonth(viewMonth);
    const me = endOfMonth(viewMonth);
    const start = startOfWeek(ms, { weekStartsOn: 0 });
    const end = endOfWeek(me, { weekStartsOn: 0 });
    return eachDayOfInterval({ start, end });
  }, [viewMonth]);

  const handleDayClick = useCallback(
    (day: Date) => {
      const d = startOfDay(day);
      if (!selStart || (selStart && selEnd)) {
        setSelStart(d);
        setSelEnd(null);
        setHoverDay(null);
        return;
      }
      const [from, to] = normalizeOrder(selStart, d);
      setSelStart(from);
      setSelEnd(to);
      onApply(toLocalISODate(from), toLocalISODate(to));
      onClose();
    },
    [selStart, selEnd, onApply, onClose],
  );

  const rangeLoHi = useMemo(() => {
    if (!selStart) return null;
    if (selEnd) return normalizeOrder(selStart, selEnd);
    if (hoverDay) return normalizeOrder(selStart, startOfDay(hoverDay));
    return null;
  }, [selStart, selEnd, hoverDay]);

  const weekdayLabels = ["S", "M", "T", "W", "T", "F", "S"];

  return (
    <AnimatePresence>
      {open ? (
        <>
          <motion.button
            key="katha-narrative-cal-backdrop"
            type="button"
            aria-label="Close calendar"
            initial={{ opacity: 0 }}
            animate={{ opacity: 1 }}
            exit={{ opacity: 0 }}
            transition={{ duration: 0.18, ease: "easeOut" }}
            className="fixed inset-0 z-40 cursor-default bg-ink-900/[0.05]"
            onClick={onClose}
          />
          <motion.div
            key="katha-narrative-cal-panel"
            role="dialog"
            aria-modal="true"
            aria-label="Choose date range"
            initial={{ opacity: 0, scale: 0.97, y: -6 }}
            animate={{ opacity: 1, scale: 1, y: 0 }}
            exit={{ opacity: 0, scale: 0.97, y: -6 }}
            transition={{ duration: 0.22, ease: [0.22, 1, 0.36, 1] }}
            className="absolute left-1/2 top-full z-50 mt-3 w-[min(calc(100vw-2rem),19rem)] -translate-x-1/2 rounded-2xl border border-parchment-200/80 bg-parchment-50/98 px-3 pb-3 pt-2.5 shadow-[0_1px_0_rgba(255,255,255,.55)_inset,0_18px_40px_-16px_rgba(31,26,20,.18)] ring-1 ring-parchment-200/35 backdrop-blur-sm"
            onMouseDown={(e) => e.stopPropagation()}
            onClick={(e) => e.stopPropagation()}
            onMouseLeave={() => setHoverDay(null)}
          >
            <div className="mb-2 flex items-center justify-between gap-2 px-0.5">
              <button
                type="button"
                onClick={() => setViewMonth((m) => subMonths(m, 1))}
                className="flex h-8 w-8 shrink-0 items-center justify-center rounded-lg text-ink-500 transition-colors duration-150 hover:bg-parchment-200/50 hover:text-ink-700"
                aria-label="Previous month"
              >
                <ChevronLeft className="h-4 w-4" strokeWidth={2} />
              </button>
              <span className="font-sans text-sm font-medium tabular-nums text-ink-700">
                {format(viewMonth, "MMMM yyyy")}
              </span>
              <button
                type="button"
                onClick={() => setViewMonth((m) => addMonths(m, 1))}
                className="flex h-8 w-8 shrink-0 items-center justify-center rounded-lg text-ink-500 transition-colors duration-150 hover:bg-parchment-200/50 hover:text-ink-700"
                aria-label="Next month"
              >
                <ChevronRight className="h-4 w-4" strokeWidth={2} />
              </button>
            </div>

            <div className="mb-1 grid grid-cols-7 gap-0.5 text-center">
              {weekdayLabels.map((w, i) => (
                <div
                  key={`wd-${i}`}
                  className="font-sans text-[10px] font-medium uppercase tracking-wide text-ink-400/90"
                >
                  {w}
                </div>
              ))}
            </div>

            <div className="grid grid-cols-7 gap-0.5">
              {gridDays.map((day) => {
                const outside = !isSameMonth(day, viewMonth);
                const isStart = Boolean(selStart && isSameDay(startOfDay(day), selStart));
                const isEnd = Boolean(selEnd && isSameDay(startOfDay(day), selEnd));
                const inHighlight =
                  Boolean(rangeLoHi && !outside && inInclusiveRange(day, rangeLoHi[0], rangeLoHi[1]));
                const isEndpoint = isStart || isEnd;
                const onlyStart = Boolean(selStart && !selEnd && isStart);

                return (
                  <button
                    key={format(day, "yyyy-MM-dd")}
                    type="button"
                    onClick={() => handleDayClick(day)}
                    onMouseEnter={() => setHoverDay(day)}
                    className={[
                      "relative flex h-9 w-full items-center justify-center rounded-lg font-sans text-[13px] tabular-nums transition-[background-color,color,box-shadow] duration-200 ease-out",
                      outside ? "text-ink-400/35" : "text-ink-700",
                      inHighlight && !outside ? "bg-accent-500/[0.15] text-ink-800" : "",
                      !inHighlight && !outside ? "hover:bg-parchment-200/55" : "",
                      isEndpoint ? "z-[1] font-medium text-ink-900 shadow-[inset_0_0_0_1px_rgba(180,87,31,0.22)]" : "",
                      onlyStart ? "ring-1 ring-accent-500/30 ring-offset-1 ring-offset-parchment-50" : "",
                    ]
                      .filter(Boolean)
                      .join(" ")}
                  >
                    {format(day, "d")}
                  </button>
                );
              })}
            </div>
            <p className="mt-2 px-0.5 text-center font-sans text-[11px] leading-snug text-ink-400">
              Tap a start day, then an end day.
            </p>
          </motion.div>
        </>
      ) : null}
    </AnimatePresence>
  );
}
