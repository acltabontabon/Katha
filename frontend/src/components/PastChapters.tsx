import { LayoutGroup, motion, useAnimate, useReducedMotion } from "framer-motion";
import { format, isValid, parseISO } from "date-fns";
import { useEffect, useMemo, useRef } from "react";
import type { ChapterSummary, KathaEntry } from "../types";
import { sourcesTouchedMetadata } from "../lib/sourcesTouched";
import { KathaArchiveDivider } from "./KathaArchiveDivider";

const MAX_VISIBLE = 5;

/** Dot top within the timeline column; h-2 (8px) → vertical center at 12px (`top-3`). */
const DOT_TOP = "top-2";

type Props = {
  summaries: ChapterSummary[];
  active: KathaEntry | null;
  onSelectChapter: (id: string) => void;
  /** Hide title blurb when nested in the mobile drawer (drawer has its own header). */
  embedded?: boolean;
};

function rangeLabelFromSummary(s: ChapterSummary): string {
  const from = parseISO(s.rangeStart);
  const to = parseISO(s.rangeEnd);
  if (!isValid(from) || !isValid(to)) return "";
  return `${format(from, "MMM d")} – ${format(to, "MMM d, yyyy")}`;
}

function rangeLabelFromEntry(entry: KathaEntry): string {
  const from = parseISO(entry.range.from);
  const to = parseISO(entry.range.to);
  if (!isValid(from) || !isValid(to)) return "";
  return `${format(from, "MMM d")} – ${format(to, "MMM d, yyyy")}`;
}

function entrySourceLabel(entry: KathaEntry): string {
  if (entry.sourceMetadata?.provider === "gitlab") return "GitLab";
  if (entry.sourceMetadata?.provider === "github") return "GitHub";
  return "GitHub";
}

function entryWriterLabel(entry: KathaEntry): string {
  const p = entry.generation.provider;
  if (p === "ollama") return "Local";
  if (p === "template") return "Template";
  return "Cloud";
}

/** Newest-first slice; if active is outside the top slice, keep it plus the newest others (still max MAX_VISIBLE). */
function visibleChapterSummaries(
  summaries: ChapterSummary[],
  active: KathaEntry | null,
): ChapterSummary[] {
  const head = summaries.slice(0, MAX_VISIBLE);
  if (!active || head.some((e) => e.id === active.id)) {
    return head;
  }
  const others = summaries.filter((e) => e.id !== active.id).slice(0, MAX_VISIBLE - 1);
  const activeSummary: ChapterSummary = {
    id: active.id,
    title: active.chapter.title,
    rangeType: active.range.preset ?? "",
    rangeStart: active.range.from,
    rangeEnd: active.range.to,
    createdAt: active.createdAt,
  };
  const merged = [activeSummary, ...others];
  return merged.sort(
    (a, b) => new Date(b.createdAt).getTime() - new Date(a.createdAt).getTime(),
  );
}

function inactiveTitleClass(rank: number, total: number): string {
  const t = Math.max(total - 1, 1);
  const fade = rank / t;
  if (fade <= 0.25) return "text-ink-700";
  if (fade <= 0.55) return "text-ink-500";
  return "text-ink-400/90";
}

const listVariants = {
  hidden: { opacity: 0 },
  visible: {
    opacity: 1,
    transition: { staggerChildren: 0.05, delayChildren: 0.04 },
  },
};

const itemVariants = {
  hidden: { opacity: 0, x: 10 },
  visible: {
    opacity: 1,
    x: 0,
    transition: { duration: 0.24, ease: [0.22, 1, 0.36, 1] },
  },
};

/** +1 → slide in from the right (going to an older row / lower in newest-first list). */
function slideSignForSelectionChange(
  prevId: string,
  nextId: string,
  visible: ChapterSummary[],
  allSummaries: ChapterSummary[],
): number {
  const pool = allSummaries.length > 0 ? allSummaries : visible;
  const row = (id: string) => visible.find((e) => e.id === id) ?? pool.find((e) => e.id === id);
  const oldIdx = visible.findIndex((e) => e.id === prevId);
  const newIdx = visible.findIndex((e) => e.id === nextId);
  if (oldIdx >= 0 && newIdx >= 0 && oldIdx !== newIdx) {
    return newIdx > oldIdx ? 1 : -1;
  }
  const a = row(prevId);
  const b = row(nextId);
  if (a && b) {
    const ta = new Date(a.createdAt).getTime();
    const tb = new Date(b.createdAt).getTime();
    if (ta !== tb) return tb < ta ? 1 : -1;
  }
  return 1;
}

const layoutSpring = { type: "spring" as const, stiffness: 380, damping: 34, mass: 0.85 };
const slidePx = 26;
const slideEase = [0.25, 0.46, 0.45, 0.94] as const;
const slideDuration = 0.36;
const activeDotLayoutId = "past-chapters-active-dot";

export function PastChapters({
  summaries,
  active,
  onSelectChapter,
  embedded = false,
}: Props) {
  const reduceMotion = useReducedMotion();
  const visibleEntries = useMemo(
    () => visibleChapterSummaries(summaries, active),
    [summaries, active],
  );
  const compact = visibleEntries.length <= 1;
  const n = visibleEntries.length;

  const [listRef, animateList] = useAnimate();
  const prevActiveIdRef = useRef<string | undefined>(undefined);

  useEffect(() => {
    const id = active?.id;
    if (reduceMotion) {
      if (id) prevActiveIdRef.current = id;
      return;
    }
    if (!id) {
      prevActiveIdRef.current = undefined;
      return;
    }
    if (prevActiveIdRef.current === id) return;
    if (prevActiveIdRef.current === undefined) {
      prevActiveIdRef.current = id;
      return;
    }
    const prevId = prevActiveIdRef.current;
    const sign = slideSignForSelectionChange(prevId, id, visibleEntries, summaries);
    const el = listRef.current;
    if (el) {
      void animateList(
        el,
        { x: [sign * slidePx, 0] },
        { duration: slideDuration, ease: slideEase },
      );
    }
    prevActiveIdRef.current = id;
  }, [active?.id, animateList, listRef, reduceMotion, summaries, visibleEntries]);

  return (
    <nav aria-label="Chapters saved in this archive" className={compact ? "space-y-3" : "space-y-4"}>
      {!embedded && (
        <header className="space-y-1">
          <p className="text-[10px] font-semibold uppercase tracking-[0.14em] text-ink-400/90">
            Archive
          </p>
          <h2 className="font-serif text-base font-medium text-ink-800">Chapters you have saved</h2>
        </header>
      )}
      <LayoutGroup id="past-chapters-list">
        <div className="-mx-1 overflow-x-hidden px-1">
          <motion.ul
            ref={listRef}
            className="flex flex-col will-change-transform"
            initial={reduceMotion ? false : "hidden"}
            animate={reduceMotion ? undefined : "visible"}
            variants={reduceMotion ? undefined : listVariants}
          >
          {visibleEntries.map((entry, index) => {
            const selected = active?.id === entry.id;
            const rank = index;
            const titleMuted = inactiveTitleClass(rank, visibleEntries.length);
            const isFirst = index === 0;
            const isLast = index === n - 1;

            return (
              <motion.li
                key={entry.id}
                variants={reduceMotion ? undefined : itemVariants}
                className={`grid grid-cols-[32px_minmax(0,1fr)] items-start gap-x-3 py-2.5 ${
                  selected
                    ? "rounded-md border border-parchment-200/45 bg-parchment-50/70 pr-2 shadow-[inset_3px_0_0_rgba(180,87,31,.42)]"
                    : ""
                }`}
              >
                <div
                  className="relative min-h-[2.5rem] w-full max-w-[32px] justify-self-center self-stretch"
                  aria-hidden
                >
                  {/* Rail: bridges previous row pb + this row pt (py-3 each) into dot center */}
                  {!isFirst ? (
                    <span className="absolute -top-6 left-1/2 z-0 h-9 w-px -translate-x-1/2 bg-parchment-200/55" />
                  ) : null}
                  {/* Rail: from dot center through this row pb + next row pt */}
                  {!isLast ? (
                    <span className="absolute left-1/2 top-3 -bottom-6 z-0 w-px -translate-x-1/2 bg-parchment-200/55" />
                  ) : null}
                  {selected && !reduceMotion ? (
                    <motion.span
                      layoutId={activeDotLayoutId}
                      transition={layoutSpring}
                      className={`absolute left-1/2 z-[1] box-border h-2 w-2 -translate-x-1/2 rounded-full ${DOT_TOP} bg-accent-500`}
                    />
                  ) : (
                    <span
                      className={`absolute left-1/2 z-[1] box-border h-2 w-2 -translate-x-1/2 rounded-full ${DOT_TOP} ${
                        selected ? "bg-accent-500" : "bg-parchment-200/90"
                      }`}
                    />
                  )}
                </div>
                <button
                  type="button"
                  title={entry.title}
                  onClick={() => onSelectChapter(entry.id)}
                  className="group min-w-0 cursor-pointer rounded-md py-0 text-left focus:outline-none focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-accent-600/35"
                >
                  <p
                    className={`min-w-0 max-w-full truncate font-serif text-sm font-medium leading-snug transition-colors duration-300 ease-out ${
                      selected
                        ? "text-accent-600"
                        : `${titleMuted} group-hover:text-ink-700 group-hover:underline group-hover:decoration-parchment-300 group-hover:underline-offset-2`
                    }`}
                  >
                    {entry.title}
                  </p>
                  <p
                    className={`mt-1 font-sans text-[11px] leading-relaxed transition-colors duration-300 ease-out ${
                      selected ? "text-ink-500" : "text-ink-400/85 group-hover:text-ink-500"
                    }`}
                  >
                    {rangeLabelFromSummary(entry)}
                  </p>
                </button>
              </motion.li>
            );
          })}
          </motion.ul>
        </div>
      </LayoutGroup>

      {!embedded && active ? (
        <div className="mt-6">
          <KathaArchiveDivider className="mb-4" />
          <p className="text-[10px] font-semibold uppercase tracking-[0.12em] text-ink-400/90">
            On this spread
          </p>
          <dl className="mt-2 space-y-2 rounded-md border border-parchment-200/40 bg-parchment-50/50 p-3 font-sans text-[10px] leading-snug text-ink-500 shadow-[inset_0_1px_0_rgba(255,255,255,.4)]">
            <div className="flex flex-wrap items-baseline justify-between gap-x-2 gap-y-0.5">
              <dt className="shrink-0 font-medium uppercase tracking-[0.06em] text-ink-400/95">
                Source
              </dt>
              <dd className="min-w-0 text-right text-ink-600">{entrySourceLabel(active)}</dd>
            </div>
            <div className="flex flex-wrap items-baseline justify-between gap-x-2 gap-y-0.5">
              <dt className="shrink-0 font-medium uppercase tracking-[0.06em] text-ink-400/95">
                Writer
              </dt>
              <dd className="min-w-0 text-right text-ink-600">{entryWriterLabel(active)}</dd>
            </div>
            <div className="flex flex-wrap items-baseline justify-between gap-x-2 gap-y-0.5">
              <dt className="shrink-0 font-medium uppercase tracking-[0.06em] text-ink-400/95">
                {sourcesTouchedMetadata(active).label}
              </dt>
              <dd className="min-w-0 max-w-[11rem] text-right text-ink-600">
                {sourcesTouchedMetadata(active).value}
              </dd>
            </div>
            <div className="flex flex-wrap items-baseline justify-between gap-x-2 gap-y-0.5">
              <dt className="shrink-0 font-medium uppercase tracking-[0.06em] text-ink-400/95">
                Range
              </dt>
              <dd className="min-w-0 max-w-[11rem] text-right text-ink-600">{rangeLabelFromEntry(active)}</dd>
            </div>
          </dl>
        </div>
      ) : null}
    </nav>
  );
}
