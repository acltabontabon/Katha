import { motion } from "framer-motion";
import { format, isSameYear } from "date-fns";
import { useMemo } from "react";
import type { KathaEntry } from "../types";
import { toRomanNumeral } from "../lib/chapterUtils";
import { chapterRevealVariants } from "../lib/motionPresets";
import { highlightNarrative } from "../lib/narrativeHighlights";
import { sourcesTouchedMetadata } from "../lib/sourcesTouched";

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
  const snapshotSource =
    entry.sourceMetadata?.provider === "gitlab"
      ? "GitLab"
      : entry.sourceMetadata?.provider === "github"
        ? "GitHub"
        : "GitHub";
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
  const highlightedOpening = useMemo(
    () => highlightNarrative(openingBlock, themeHints),
    [openingBlock, themeHints],
  );
  const sourcesLine = sourcesTouchedMetadata(entry);

  const chapterMark =
    archivePlacing && archivePlacing.total > 0
      ? `Chapter ${toRomanNumeral(archivePlacing.index)}`
      : "Chapter";

  return (
    <motion.header
      initial="hidden"
      animate="visible"
      variants={chapterRevealVariants}
      className={`mb-0 w-full max-w-3xl pb-5 sm:pb-6 ${focusMode ? "lg:pb-8" : ""}`}
    >
      <motion.div
        initial={{ opacity: 0, y: 8 }}
        animate={{ opacity: revealStage >= 1 ? 1 : 0, y: revealStage >= 1 ? 0 : 8 }}
        transition={{ duration: 0.26 }}
        className="space-y-1"
      >
        <p className="text-[10px] font-semibold uppercase tracking-[0.16em] text-ink-400">
          {chapterMark}
          {archivePlacing && archivePlacing.total > 1 ? (
            <span className="font-normal text-ink-400/70"> · {archivePlacing.total} in your archive</span>
          ) : null}
        </p>
        <p className="font-serif text-sm leading-snug text-ink-500 sm:text-[0.95rem]">
          {rangeLabel ? <span className="text-ink-600">{rangeLabel}</span> : null}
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
        className={`mt-6 whitespace-pre-line font-sans leading-[1.75] text-ink-800 ${focusMode ? "text-xl" : "text-lg sm:text-[1.125rem]"}`}
      >
        {highlightedOpening}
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
              className="inline-flex max-w-full items-center border border-parchment-200/55 bg-parchment-50/40 px-2.5 py-1 font-serif text-[11px] font-medium leading-snug text-ink-600"
            >
              {t}
            </span>
          ))}
        </motion.div>
      ) : null}

      <motion.div
        initial={{ opacity: 0 }}
        animate={{ opacity: revealStage >= 3 ? 1 : 0 }}
        transition={{ duration: 0.24 }}
        className="mt-8 font-sans text-ink-500"
      >
        <details className="group">
          <summary className="cursor-pointer text-xs font-medium text-ink-400 hover:text-ink-500">
            {sourcesLine.label} · Lineage from {snapshotSource}
          </summary>
          <div className="mt-3 space-y-1 text-xs leading-relaxed text-ink-500">
            <p>{sourcesLine.value}</p>
            {entry.generation.provider === "ollama" ? (
              <p className="text-ink-400">
                Shaped with local AI ({entry.generation.modelName || "qwen3:8b"}).
              </p>
            ) : (
              <p className="text-ink-400">Development mode generation.</p>
            )}
          </div>
        </details>
      </motion.div>
    </motion.header>
  );
}
