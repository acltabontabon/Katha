import { motion } from "framer-motion";
import { format, isSameYear } from "date-fns";
import { useMemo } from "react";
import type { KathaEntry } from "../types";
import { toRomanNumeral } from "../lib/chapterUtils";
import { chapterRevealVariants } from "../lib/motionPresets";
import { highlightNarrative } from "../lib/narrativeHighlights";

type Props = {
  entry: KathaEntry;
  revealStage?: number;
  focusMode?: boolean;
  archivePlacing?: { index: number; total: number } | null;
};

function formatRange(fromIso: string, toIso: string): string {
  const from = new Date(fromIso);
  const to = new Date(toIso);
  if (Number.isNaN(from.getTime()) || Number.isNaN(to.getTime())) {
    return "";
  }
  if (isSameYear(from, to)) {
    if (format(from, "yyyy-MM-dd") === format(to, "yyyy-MM-dd")) {
      return format(from, "MMMM d, yyyy");
    }
    return `${format(from, "MMM d")} – ${format(to, "MMM d, yyyy")}`;
  }
  return `${format(from, "MMM d, yyyy")} – ${format(to, "MMM d, yyyy")}`;
}

export function ChapterHero({
  entry,
  revealStage = 4,
  focusMode = false,
  archivePlacing = null,
}: Props) {
  const rangeLabel =
    entry.range.label?.trim() ||
    (entry.range.from && entry.range.to ? formatRange(entry.range.from, entry.range.to) : "");
  const themeHints = useMemo(() => {
    const hints: string[] = [...entry.chapter.tags];
    const cf = entry.chapter.carryForward;
    if (cf?.version === 2) {
      const pushShort = (s: string | undefined, maxWords: number) => {
        const t = (s ?? "").trim();
        if (!t) return;
        const words = t.split(/\s+/).filter(Boolean);
        hints.push(words.length <= maxWords ? t : words.slice(0, maxWords).join(" "));
      };
      for (const x of cf.keepGoingWith ?? []) {
        pushShort(x, 8);
      }
      for (const x of cf.whatMovedForwardLines ?? []) {
        pushShort(x, 12);
      }
      pushShort(cf.whatMovedForward, 8);
      pushShort(cf.whyItMattered, 8);
      pushShort(cf.takeaway, 10);
      pushShort(cf.oneSentence, 10);
    } else if (cf) {
      const s = cf.summary?.trim();
      if (s) hints.push(s.split(/\s+/).slice(0, 8).join(" "));
    } else if (entry.material.thread.label?.trim()) {
      hints.push(entry.material.thread.label.trim());
    }
    return hints.filter(Boolean);
  }, [entry.chapter.tags, entry.chapter.carryForward, entry.material.thread.label]);
  const openingBlock = useMemo(() => {
    const parts = [entry.chapter.openingLine.trim(), ...entry.chapter.body.map((p) => p.trim())].filter(
      Boolean,
    );
    return parts.join("\n\n");
  }, [entry.chapter.openingLine, entry.chapter.body]);
  const bodyParagraphs = useMemo(
    () => openingBlock.split(/\n\n+/).map((p) => p.trim()).filter(Boolean),
    [openingBlock],
  );
  const chapterMark =
    archivePlacing && archivePlacing.total > 0
      ? `Chapter ${toRomanNumeral(archivePlacing.index)}`
      : "Chapter";

  return (
    <motion.header
      initial="hidden"
      animate="visible"
      variants={chapterRevealVariants}
      className={`mb-0 w-full pb-5 sm:pb-6 ${focusMode ? "lg:pb-8" : ""}`}
    >
      <motion.div
        initial={{ opacity: 0, y: 8 }}
        animate={{ opacity: revealStage >= 1 ? 1 : 0, y: revealStage >= 1 ? 0 : 8 }}
        transition={{ duration: 0.26 }}
        className="space-y-1"
      >
        <p className="text-[10px] font-semibold uppercase tracking-[0.16em] text-ink-400/95">
          {chapterMark}
          {archivePlacing && archivePlacing.total > 1 ? (
            <span className="font-normal text-ink-400/75"> · {archivePlacing.total} in your archive</span>
          ) : null}
        </p>
        <p className="font-serif text-sm leading-snug text-ink-500/95 sm:text-[0.95rem]">
          {rangeLabel ? <span className="text-ink-600/95">{rangeLabel}</span> : null}
        </p>
      </motion.div>

      <motion.h2
        initial={{ opacity: 0, y: 12 }}
        animate={{ opacity: revealStage >= 1 ? 1 : 0, y: revealStage >= 1 ? 0 : 12 }}
        transition={{ duration: 0.32 }}
        className={`mt-5 font-serif font-semibold leading-[1.12] tracking-tight text-ink-900 ${focusMode ? "text-4xl sm:text-5xl lg:text-6xl" : "text-4xl sm:text-5xl lg:text-[2.75rem]"}`}
      >
        {entry.chapter.title}
      </motion.h2>

      <motion.div
        initial={{ opacity: 0, y: 10 }}
        animate={{ opacity: revealStage >= 2 ? 1 : 0, y: revealStage >= 2 ? 0 : 10 }}
        transition={{ duration: 0.28 }}
        className={`mt-7 border-t border-parchment-200/45 pt-8 selection:bg-parchment-200/50 selection:text-ink-900 ${focusMode ? "space-y-5 text-[1.125rem] sm:text-xl" : "space-y-5 text-[1.0625rem] sm:text-[1.125rem]"}`}
      >
        {bodyParagraphs.map((para, i) => (
          <p
            key={i}
            className={`hyphens-auto text-justify font-serif leading-[1.88] text-ink-800/88 [text-wrap:pretty] tracking-[0.012em] ${
              i === 0
                ? "first-letter:float-left first-letter:mr-2.5 first-letter:mt-1 first-letter:font-serif first-letter:text-[2.65rem] first-letter:font-semibold first-letter:leading-[0.68] first-letter:text-accent-600/72 sm:first-letter:text-[2.95rem]"
                : "indent-[1.45em]"
            }`}
          >
            {highlightNarrative(para, themeHints)}
          </p>
        ))}
      </motion.div>

      {entry.chapter.tags.length > 0 ? (
        <motion.div
          initial={{ opacity: 0 }}
          animate={{ opacity: revealStage >= 2 ? 1 : 0 }}
          transition={{ duration: 0.24 }}
          className="mt-6 flex flex-wrap gap-2"
        >
          {entry.chapter.tags.map((t) => (
            <span
              key={t}
              className="inline-flex max-w-full items-center border border-parchment-200/38 bg-parchment-100/35 px-2.5 py-1 font-serif text-[11px] font-medium leading-snug text-ink-600/88"
            >
              {t}
            </span>
          ))}
        </motion.div>
      ) : null}
    </motion.header>
  );
}
