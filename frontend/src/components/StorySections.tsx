import { motion, useReducedMotion } from "framer-motion";
import { AnimatePresence } from "./ui/AnimatePresence";
import {
  Bookmark,
  ChevronDown,
  CornerDownRight,
  Layers,
  Lightbulb,
  MessageSquareQuote,
} from "lucide-react";
import { useMemo, useState } from "react";
import type { KathaEntry } from "../types";
import { fragmentProjectDisplayName, joinFragmentDetails } from "../lib/fragmentDisplay";
import { resolveCarryForwardView } from "../lib/carryForwardView";
import { buildFragmentsGatheredLine, deriveWritingMode, humanizeFragmentSourceName } from "../lib/postStory";
import { cardContainerVariants } from "../lib/motionPresets";
import { KathaArchiveDivider } from "./KathaArchiveDivider";

type Props = {
  entry: KathaEntry;
  revealStage?: number;
  focusMode?: boolean;
};

const EYEBROW =
  "mb-1.5 text-[10px] font-semibold uppercase tracking-[0.2em] text-ink-400/90 sm:tracking-[0.22em]";

/** Carry-forward: one icon column, one text column; body uses col-start-2 to align with labels. */
const CF_GRID = "grid grid-cols-[auto_1fr] items-start gap-x-1.5 gap-y-1";

const CF_SUBHEAD =
  "font-sans text-[11px] font-semibold tracking-wide text-ink-500/95 leading-snug pt-0.5";

const CF_COL2 = "col-start-2 min-w-0";

const ICON_SUB = "mt-0.5 h-3.5 w-3.5 shrink-0 text-ink-400/90";

/** Same reading measure as ChapterHero body—left-aligned within the page column (no mx-auto). */
const MARGINALIA = "mt-8 w-full max-w-3xl sm:mt-10";

const PASCAL_IDENTIFIER = /\b[A-Z][a-z]+(?:[A-Z][a-z]+)+\b/g;

function escapeRegex(s: string): string {
  return s.replace(/[.*+?^${}()|[\]\\]/g, "\\$&");
}

function sentenceCaseLedgerLabel(s: string): string {
  const t = s.trim().replace(/\s+/g, " ");
  if (!t) return t;
  return t
    .split(" ")
    .map((w, i) => {
      const lower = w.toLowerCase();
      if (i === 0) return lower.charAt(0).toUpperCase() + lower.slice(1);
      return lower;
    })
    .join(" ");
}

type PresentedEvidence = { displayLabel: string; displayItems: string[] };

/** Display-only: peel PascalCase tokens from labels into items; quiet sentence-case for group titles. */
export function presentEvidenceGroup(label: string, items: string[]): PresentedEvidence {
  const idMatches = [...label.matchAll(new RegExp(PASCAL_IDENTIFIER.source, "g"))].map((m) => m[0]);
  let cleaned = label;
  for (const id of idMatches) {
    cleaned = cleaned.replace(new RegExp(`\\b${escapeRegex(id)}\\b`, "g"), " ");
  }
  cleaned = cleaned.replace(/\s+/g, " ").trim();
  cleaned = cleaned.replace(/\bFunctionality\b\s*$/i, "").trim();

  if (!cleaned) {
    return { displayLabel: label.trim(), displayItems: [...items] };
  }

  const itemLower = new Set(items.map((x) => x.toLowerCase()));
  const extra: string[] = [];
  for (const id of idMatches) {
    if (!itemLower.has(id.toLowerCase())) {
      extra.push(id);
      itemLower.add(id.toLowerCase());
    }
  }

  return {
    displayLabel: sentenceCaseLedgerLabel(cleaned),
    displayItems: [...items, ...extra],
  };
}

function FragmentRows({
  groups,
  titleClass,
  detailClass,
}: {
  groups: KathaEntry["material"]["fragments"];
  titleClass: string;
  detailClass: string;
}) {
  return (
    <div className="space-y-3">
      {groups.map((g) => {
        const name = humanizeFragmentSourceName(g) ?? fragmentProjectDisplayName(g);
        const line = joinFragmentDetails(g.details);
        const fullPath = g.source?.trim();
        const pathTooltip = fullPath && fullPath.toLowerCase() !== name.toLowerCase() ? fullPath : undefined;
        return (
          <div key={g.source || name}>
            <p className={titleClass} title={pathTooltip}>
              {name}
            </p>
            {line ? <p className={detailClass}>{line}</p> : null}
          </div>
        );
      })}
    </div>
  );
}

function PlainWordsBlock({ summary }: { summary: string }) {
  return (
    <div className={CF_GRID}>
      <MessageSquareQuote className={ICON_SUB} strokeWidth={1.5} aria-hidden />
      <span className={CF_SUBHEAD}>In plain words</span>
      <p
        className={`${CF_COL2} font-sans text-[14px] leading-relaxed text-ink-700/95 sm:text-[15px]`}
      >
        {summary}
      </p>
    </div>
  );
}

function EvidenceBlock({ evidence }: { evidence: NonNullable<ReturnType<typeof resolveCarryForwardView>>["evidence"] }) {
  if (evidence.length === 0) return null;
  return (
    <div className={CF_GRID}>
      <Layers className={ICON_SUB} strokeWidth={1.5} aria-hidden />
      <span className={CF_SUBHEAD}>What backed it up</span>
      <div className={`${CF_COL2} space-y-2.5 font-sans text-[12px] leading-snug text-ink-600/95 sm:text-[13px]`}>
        {evidence.map((g, i) => {
          const { displayLabel, displayItems } = presentEvidenceGroup(g.label, g.items);
          return (
            <div key={`${g.label}-${i}`} className="space-y-0.5">
              <p className="text-[11px] font-medium text-ink-600/95">{displayLabel}</p>
              {displayItems.length > 0 ? <p>{displayItems.join(" · ")}</p> : null}
            </div>
          );
        })}
      </div>
    </div>
  );
}

function NextThreadBlock({ next }: { next: string }) {
  return (
    <div className={CF_GRID}>
      <CornerDownRight className={ICON_SUB} strokeWidth={1.5} aria-hidden />
      <span className={CF_SUBHEAD}>Next thread</span>
      <p className={`${CF_COL2} font-sans text-[13px] leading-relaxed text-ink-700/95 sm:text-[14px]`}>{next}</p>
    </div>
  );
}

function TakeawayBlock({ takeaway }: { takeaway: string }) {
  return (
    <div className={CF_GRID}>
      <Lightbulb className={ICON_SUB} strokeWidth={1.5} aria-hidden />
      <span className={CF_SUBHEAD}>What became clearer</span>
      <p className={`${CF_COL2} font-sans text-[13px] leading-relaxed text-ink-700/95 sm:text-[14px]`}>{takeaway}</p>
    </div>
  );
}

export function StorySections({ entry, revealStage = 4, focusMode = false }: Props) {
  const reduceMotion = useReducedMotion();
  const [openSourceFragments, setOpenSourceFragments] = useState(false);
  const [openLine, setOpenLine] = useState(true);

  const mode = useMemo(() => deriveWritingMode(entry), [entry]);

  const fragmentGroups = useMemo(
    () =>
      entry.material.fragments.filter(
        (f) => f.details.some((d) => d.trim() !== "") || f.source.trim() !== "",
      ),
    [entry.material.fragments],
  );

  const cfView = useMemo(() => resolveCarryForwardView(entry, mode), [entry, mode]);
  const gatheredLine = useMemo(() => buildFragmentsGatheredLine(entry), [entry]);
  const closing = entry.chapter.closingLine?.trim();

  const showFieldNoteFragments = mode === "field_note" && fragmentGroups.length > 0 && !cfView;
  const titleQuiet = "font-sans text-[12px] font-medium text-ink-700/95";
  const detailQuiet = "mt-1 font-sans text-[12px] leading-snug text-ink-500/95";

  return (
    <AnimatePresence>
      <motion.article
        key={entry.id}
        initial={reduceMotion ? false : { opacity: 0, y: 10 }}
        animate={reduceMotion ? undefined : { opacity: 1, y: 0 }}
        exit={reduceMotion ? undefined : { opacity: 0, y: -6 }}
        transition={{ duration: 0.28 }}
        className={`${MARGINALIA} space-y-5 ${focusMode ? "sm:space-y-6" : ""}`}
      >
        <KathaArchiveDivider className="mb-8 sm:mb-10" />
        {showFieldNoteFragments ? (
          <motion.div
            variants={cardContainerVariants}
            initial="hidden"
            animate={revealStage >= 3 ? "visible" : "hidden"}
            className="space-y-2"
          >
            {gatheredLine ? (
              <p className="font-sans text-[13px] leading-relaxed text-ink-600/95">{gatheredLine}</p>
            ) : null}
            <button
              type="button"
              onClick={() => setOpenSourceFragments((v) => !v)}
              className="flex w-full items-center justify-between gap-2 py-1 text-left font-sans text-[12px] font-medium text-ink-500 underline decoration-parchment-300/80 decoration-1 underline-offset-2 hover:text-ink-700"
            >
              <span>View source fragments</span>
              <ChevronDown
                className={`h-4 w-4 shrink-0 text-ink-400 transition-transform ${openSourceFragments ? "rotate-180" : ""}`}
              />
            </button>
            {openSourceFragments ? (
              <FragmentRows
                groups={fragmentGroups}
                titleClass={`${titleQuiet} tracking-tight`}
                detailClass={detailQuiet}
              />
            ) : null}
          </motion.div>
        ) : null}

        {cfView && cfView.summary ? (
          <motion.section
            variants={cardContainerVariants}
            initial="hidden"
            animate={revealStage >= 4 ? "visible" : "hidden"}
            className="space-y-4 rounded-sm border-l-2 border-accent-500/20 bg-parchment-50/45 py-4 pl-3 pr-3 sm:pl-4"
          >
            <div className={CF_GRID}>
              <Bookmark className={ICON_SUB} strokeWidth={1.5} aria-hidden />
              <p className={`${EYEBROW} mb-0`}>Worth carrying forward</p>
            </div>

            <PlainWordsBlock summary={cfView.summary} />
            <EvidenceBlock evidence={cfView.evidence} />
            {cfView.nextThread ? <NextThreadBlock next={cfView.nextThread} /> : null}
            {cfView.takeaway ? <TakeawayBlock takeaway={cfView.takeaway} /> : null}
          </motion.section>
        ) : null}

        {closing ? (
          <motion.section
            variants={cardContainerVariants}
            initial="hidden"
            animate={revealStage >= 4 ? "visible" : "hidden"}
            className="pt-2"
          >
            <KathaArchiveDivider className="mb-4" />
            <button
              type="button"
              onClick={() => setOpenLine((v) => !v)}
              className="flex w-full items-start justify-between gap-3 text-left"
            >
              <div>
                <p className={EYEBROW}>Line to keep</p>
                <p className="font-sans text-[12px] font-medium text-ink-600">A phrase worth carrying</p>
              </div>
              <ChevronDown
                className={`mt-0.5 h-4 w-4 shrink-0 text-ink-400 transition-transform ${openLine ? "rotate-180" : ""}`}
              />
            </button>
            {openLine ? (
              <p className="mt-2 font-serif text-lg font-medium leading-snug text-ink-900 sm:text-xl">{closing}</p>
            ) : null}
          </motion.section>
        ) : null}
      </motion.article>
    </AnimatePresence>
  );
}
