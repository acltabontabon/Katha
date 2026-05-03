import { LayoutGroup, motion, useReducedMotion } from "framer-motion";
import { format, isValid, parseISO } from "date-fns";
import { useMemo } from "react";
import type { ChapterSummary, KathaEntry } from "../types";
import { sourcesTouchedMetadata } from "../lib/sourcesTouched";
import { KathaArchiveDivider } from "./KathaArchiveDivider";

const MAX_VISIBLE = 5;

/** Dot top within the timeline column; h-2 (8px) → vertical center at 12px (`top-3`). */
const DOT_TOP = "top-2";

/** Center on the rail without `translate-x` so Framer `layoutId` transforms do not fight Tailwind translate. */
const DOT_BOX = `absolute z-[1] left-[calc(50%-0.25rem)] box-border h-2 w-2 rounded-full ${DOT_TOP}`;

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
  if (fade <= 0.25) return "text-ink-600/88";
  if (fade <= 0.55) return "text-ink-500/88";
  return "text-ink-400/82";
}

const listVariants = {
  hidden: { opacity: 0 },
  visible: {
    opacity: 1,
    transition: { staggerChildren: 0.05, delayChildren: 0.04 },
  },
};

const itemVariants = {
  hidden: { opacity: 0 },
  visible: {
    opacity: 1,
    transition: { duration: 0.2, ease: [0.22, 1, 0.36, 1] },
  },
};

const layoutSpring = { type: "spring" as const, stiffness: 380, damping: 34, mass: 0.85 };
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

  return (
    <nav aria-label="Chapters saved in this archive" className={compact ? "space-y-3" : "space-y-4"}>
      {!embedded && (
        <header className="space-y-1">
          <p className="text-[10px] font-semibold uppercase tracking-[0.14em] text-ink-400/95">
            Archive
          </p>
          <h2 className="font-serif text-base font-medium text-ink-700/95">Chapters you have saved</h2>
        </header>
      )}
      <LayoutGroup id="past-chapters-list">
        <div className="-mx-1 overflow-x-hidden px-1">
          <motion.ul
            className="flex flex-col"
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
                className="grid grid-cols-[32px_minmax(0,1fr)] items-start gap-x-3 py-2.5"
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
                      className={`${DOT_BOX} bg-accent-600`}
                    />
                  ) : (
                    <span
                      className={`${DOT_BOX} ${selected ? "bg-accent-600" : "bg-parchment-200/80"}`}
                    />
                  )}
                </div>
                <button
                  type="button"
                  title={entry.title}
                  onClick={() => onSelectChapter(entry.id)}
                  className="group min-w-0 w-full cursor-pointer rounded-sm py-1 text-left transition-colors duration-200 ease-out focus:outline-none focus-visible:ring-1 focus-visible:ring-accent-600/25 focus-visible:ring-inset"
                >
                  <p
                    className={`min-w-0 max-w-full truncate font-serif text-sm leading-snug transition-colors duration-300 ease-out ${
                      selected
                        ? "font-semibold text-ink-900 group-hover:text-ink-900"
                        : `font-medium ${titleMuted} group-hover:text-ink-600 group-hover:underline group-hover:decoration-parchment-300/90 group-hover:underline-offset-2`
                    }`}
                  >
                    {entry.title}
                  </p>
                  <p
                    className={`mt-1 font-sans text-[11px] leading-relaxed transition-colors duration-300 ease-out ${
                      selected ? "text-ink-500/90 group-hover:text-ink-500" : "text-ink-400/78 group-hover:text-ink-500/85"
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
          <p className="text-[10px] font-semibold uppercase tracking-[0.12em] text-ink-400/95">
            On this spread
          </p>
          <dl className="mt-2 space-y-2 rounded-md border border-parchment-200/32 bg-parchment-100/45 p-3 font-sans text-[10px] leading-snug text-ink-500/95 shadow-[inset_0_1px_0_rgba(255,255,255,.35)]">
            <div className="flex flex-wrap items-baseline justify-between gap-x-2 gap-y-0.5">
              <dt className="shrink-0 font-medium uppercase tracking-[0.06em] text-ink-400/95">
                Source
              </dt>
              <dd className="min-w-0 text-right text-ink-600/92">{entrySourceLabel(active)}</dd>
            </div>
            <div className="flex flex-wrap items-baseline justify-between gap-x-2 gap-y-0.5">
              <dt className="shrink-0 font-medium uppercase tracking-[0.06em] text-ink-400/95">
                Writer
              </dt>
              <dd className="min-w-0 text-right text-ink-600/92">{entryWriterLabel(active)}</dd>
            </div>
            <div className="flex flex-wrap items-baseline justify-between gap-x-2 gap-y-0.5">
              <dt className="shrink-0 font-medium uppercase tracking-[0.06em] text-ink-400/95">
                {sourcesTouchedMetadata(active).label}
              </dt>
              <dd className="min-w-0 max-w-[11rem] text-right text-ink-600/92">
                {sourcesTouchedMetadata(active).value}
              </dd>
            </div>
            <div className="flex flex-wrap items-baseline justify-between gap-x-2 gap-y-0.5">
              <dt className="shrink-0 font-medium uppercase tracking-[0.06em] text-ink-400/95">
                Range
              </dt>
              <dd className="min-w-0 max-w-[11rem] text-right text-ink-600/92">{rangeLabelFromEntry(active)}</dd>
            </div>
          </dl>
        </div>
      ) : null}
    </nav>
  );
}
