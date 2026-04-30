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
import {
  useCallback,
  useEffect,
  useLayoutEffect,
  useMemo,
  useRef,
  useState,
  type RefObject,
} from "react";
import { AnimatePresence } from "./ui/AnimatePresence";

const GAP_PX = 14;
/** Minimum space below the pill so the calendar clears the primary CTA (approx. one button + margin). */
const CLEARANCE_BELOW_PILL = 56;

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

type Placement = "below" | "above";

type Props = {
  open: boolean;
  onClose: () => void;
  fromISO: string;
  toISO: string;
  onApply: (fromISO: string, toISO: string) => void;
  anchorRef: RefObject<HTMLElement | null>;
};

export function NarrativeDateRangePopover({
  open,
  onClose,
  fromISO,
  toISO,
  onApply,
  anchorRef,
}: Props) {
  const [viewMonth, setViewMonth] = useState(() => startOfMonth(new Date()));
  const [selStart, setSelStart] = useState<Date | null>(null);
  const [selEnd, setSelEnd] = useState<Date | null>(null);
  const [hoverDay, setHoverDay] = useState<Date | null>(null);
  const [placement, setPlacement] = useState<Placement>("below");
  const panelRef = useRef<HTMLDivElement>(null);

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

  const updatePlacement = useCallback(() => {
    const anchor = anchorRef.current;
    if (!anchor) return;
    const rect = anchor.getBoundingClientRect();
    const h = panelRef.current?.offsetHeight ?? 288;
    const spaceBelow = window.innerHeight - rect.bottom - GAP_PX;
    const spaceAbove = rect.top - GAP_PX;
    const minBelow = h + CLEARANCE_BELOW_PILL;
    const minAbove = h + 8;
    const fitsBelow = spaceBelow >= minBelow;
    const fitsAbove = spaceAbove >= minAbove;
    if (fitsBelow) setPlacement("below");
    else if (fitsAbove) setPlacement("above");
    else setPlacement(spaceAbove >= spaceBelow ? "above" : "below");
  }, [anchorRef]);

  useLayoutEffect(() => {
    if (!open) return;
    updatePlacement();
    const id = window.requestAnimationFrame(() => updatePlacement());
    return () => window.cancelAnimationFrame(id);
  }, [open, viewMonth, updatePlacement]);

  useEffect(() => {
    if (!open) return;
    const onResize = () => updatePlacement();
    window.addEventListener("resize", onResize);
    return () => window.removeEventListener("resize", onResize);
  }, [open, updatePlacement]);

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

  const positionClass =
    placement === "below"
      ? "left-1/2 top-full mt-[14px] -translate-x-1/2"
      : "left-1/2 bottom-full mb-[14px] -translate-x-1/2";

  const enterY = placement === "below" ? 6 : -6;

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
            className="fixed inset-0 z-40 cursor-default bg-ink-900/[0.04]"
            onClick={onClose}
          />
          <motion.div
            ref={panelRef}
            key="katha-narrative-cal-panel"
            role="dialog"
            aria-modal="true"
            aria-label="Choose date range"
            initial={{ opacity: 0, scale: 0.98, y: enterY }}
            animate={{ opacity: 1, scale: 1, y: 0 }}
            exit={{ opacity: 0, scale: 0.98, y: enterY }}
            transition={{ duration: 0.22, ease: [0.22, 1, 0.36, 1] }}
            className={`absolute z-50 w-[min(calc(100vw-2rem),19rem)] ${positionClass} rounded-2xl border border-parchment-200/65 bg-[#faf7f1] px-3 pb-3 pt-2.5 shadow-[0_1px_0_rgba(255,255,255,.7)_inset,0_6px_20px_-10px_rgba(31,26,20,.1)]`}
            onMouseDown={(e) => e.stopPropagation()}
            onClick={(e) => e.stopPropagation()}
            onMouseLeave={() => setHoverDay(null)}
          >
            <div className="mb-2 grid grid-cols-[2.25rem_1fr_2.25rem] items-center gap-1 px-0.5">
              <button
                type="button"
                onClick={() => setViewMonth((m) => subMonths(m, 1))}
                className="flex h-8 w-9 items-center justify-center self-center rounded-lg text-ink-400 transition-colors duration-150 hover:bg-parchment-200/45 hover:text-ink-700"
                aria-label="Previous month"
              >
                <ChevronLeft className="h-4 w-4" strokeWidth={2} />
              </button>
              <span className="min-w-0 text-center font-sans text-sm font-medium tabular-nums text-ink-700">
                {format(viewMonth, "MMMM yyyy")}
              </span>
              <button
                type="button"
                onClick={() => setViewMonth((m) => addMonths(m, 1))}
                className="flex h-8 w-9 items-center justify-center justify-self-end rounded-lg text-ink-400 transition-colors duration-150 hover:bg-parchment-200/45 hover:text-ink-700"
                aria-label="Next month"
              >
                <ChevronRight className="h-4 w-4" strokeWidth={2} />
              </button>
            </div>

            <div className="mb-1.5 grid grid-cols-7 gap-0.5 text-center">
              {weekdayLabels.map((w, i) => (
                <div
                  key={`wd-${i}`}
                  className="pointer-events-none select-none font-sans text-[10px] font-medium uppercase tracking-wide text-ink-500/85"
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
                const inMiddle =
                  Boolean(
                    rangeLoHi &&
                      !outside &&
                      inInclusiveRange(day, rangeLoHi[0], rangeLoHi[1]) &&
                      !isStart &&
                      !isEnd,
                  );
                const isEndpoint = isStart || isEnd;
                const onlyStart = Boolean(selStart && !selEnd && isStart);

                return (
                  <button
                    key={format(day, "yyyy-MM-dd")}
                    type="button"
                    disabled={outside}
                    onClick={() => !outside && handleDayClick(day)}
                    onMouseEnter={() => !outside && setHoverDay(day)}
                    className={[
                      "relative flex h-9 w-full items-center justify-center rounded-lg font-sans text-[13px] tabular-nums transition-[background-color,color,opacity] duration-200 ease-out",
                      outside
                        ? "cursor-default opacity-[0.38] text-ink-400"
                        : "text-ink-700",
                      inMiddle
                        ? "bg-accent-500/[0.06] text-ink-700 hover:bg-accent-500/[0.09]"
                        : "",
                      !outside && !inMiddle && !isEndpoint
                        ? "hover:bg-parchment-200/50 active:bg-parchment-200/65"
                        : "",
                      isEndpoint
                        ? "z-[1] bg-parchment-200/90 font-semibold text-ink-900"
                        : "",
                      onlyStart ? "ring-1 ring-accent-500/25" : "",
                    ]
                      .filter(Boolean)
                      .join(" ")}
                  >
                    {format(day, "d")}
                  </button>
                );
              })}
            </div>
            <p className="mt-2.5 px-1 text-center font-sans text-xs leading-snug text-ink-500/95">
              Choose the first and last day of your chapter.
            </p>
          </motion.div>
        </>
      ) : null}
    </AnimatePresence>
  );
}
