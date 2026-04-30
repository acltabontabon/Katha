import { motion } from "framer-motion";
import { format, isSameYear } from "date-fns";
import { useMemo } from "react";
import type { KathaEntry } from "../types";
import { presetEyebrow, themeFromTitle } from "../lib/chapterUtils";
import { chapterRevealVariants } from "../lib/motionPresets";
import { highlightNarrative } from "../lib/narrativeHighlights";

type Props = {
  entry: KathaEntry;
  revealStage?: number;
  focusMode?: boolean;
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

export function ChapterHero({ entry, revealStage = 4, focusMode = false }: Props) {
  const workstreams = Array.isArray(entry.workstreams) ? entry.workstreams : [];
  const rangeLabel = formatRange(entry.range.from, entry.range.to);
  const eyebrow = presetEyebrow(entry.range.preset);
  const parsedTheme = themeFromTitle(entry.title);
  const diag = entry.generation.diagnostics;
  const repoCount =
    typeof diag?.repoCount === "number" && diag.repoCount > 0
      ? diag.repoCount
      : workstreams.length;
  const themeChips = [
    parsedTheme,
    ...workstreams.slice(0, 2),
    ...entry.themes.slice(0, 2),
  ].filter(Boolean) as string[];
  const uniqueThemes = [...new Set(themeChips)].slice(0, 4);
  const activityCount = entry.timeline.length;
  const themeHints = useMemo(
    () => [...workstreams, ...entry.themes, parsedTheme].filter(Boolean) as string[],
    [workstreams, entry.themes, parsedTheme],
  );
  const highlightedNarrative = useMemo(
    () => highlightNarrative(entry.opening || entry.narrative, themeHints),
    [entry.opening, entry.narrative, themeHints],
  );
  const generationLabel =
    entry.generation.provider === "ollama"
      ? `Generated with Ollama: ${entry.generation.modelName || "qwen2.5:7b"}`
      : "Generated in development mode";

  return (
    <motion.header
      initial="hidden"
      animate="visible"
      variants={chapterRevealVariants}
      className={`mb-10 rounded-3xl border border-parchment-200/90 bg-gradient-to-b from-parchment-50 to-parchment-100/80 p-8 shadow-paper sm:p-10 ${focusMode ? "sm:p-12" : ""}`}
    >
      <motion.p
        initial={{ opacity: 0, y: 8 }}
        animate={{ opacity: revealStage >= 1 ? 1 : 0, y: revealStage >= 1 ? 0 : 8 }}
        transition={{ duration: 0.24 }}
        className="font-sans text-xs font-medium uppercase tracking-[0.2em] text-ink-400"
      >
        Chapter · {eyebrow}
      </motion.p>
      <motion.h2
        initial={{ opacity: 0, y: 12 }}
        animate={{ opacity: revealStage >= 1 ? 1 : 0, y: revealStage >= 1 ? 0 : 12 }}
        transition={{ duration: 0.3 }}
        className={`mt-3 font-serif font-semibold leading-tight tracking-tight text-ink-900 ${focusMode ? "text-4xl sm:text-5xl lg:text-6xl" : "text-3xl sm:text-4xl lg:text-5xl"}`}
      >
        {entry.title}
      </motion.h2>
      {rangeLabel && (
        <motion.p
          initial={{ opacity: 0 }}
          animate={{ opacity: revealStage >= 1 ? 1 : 0 }}
          transition={{ duration: 0.24 }}
          className="mt-3 font-sans text-sm font-medium text-ink-500"
        >
          {rangeLabel}
        </motion.p>
      )}
      <motion.p
        initial={{ opacity: 0, y: 10 }}
        animate={{ opacity: revealStage >= 2 ? 1 : 0, y: revealStage >= 2 ? 0 : 10 }}
        transition={{ duration: 0.28 }}
        className={`mt-5 max-w-2xl font-sans leading-relaxed text-ink-600 ${focusMode ? "text-lg" : "text-base"}`}
      >
        {entry.summary}
      </motion.p>

      <motion.div
        initial={{ opacity: 0 }}
        animate={{ opacity: revealStage >= 2 ? 1 : 0 }}
        transition={{ duration: 0.24 }}
        className="mt-6 flex flex-wrap gap-2"
      >
        <span className="inline-flex items-center rounded-full bg-parchment-200/60 px-3 py-1 text-xs font-medium text-ink-700">
          {activityCount} activit{activityCount === 1 ? "y" : "ies"}
        </span>
        <span className="inline-flex items-center rounded-full bg-parchment-200/60 px-3 py-1 text-xs font-medium text-ink-700">
          {repoCount} repositor
          {repoCount === 1 ? "y" : "ies"}
        </span>
        {uniqueThemes.map((t) => (
          <motion.span
            key={t}
            whileHover={{ y: -1 }}
            className="inline-flex items-center rounded-full border border-accent-200/80 bg-accent-200/25 px-3 py-1 text-xs font-medium text-accent-600"
          >
            {t}
          </motion.span>
        ))}
        <span className="inline-flex items-center rounded-full border border-parchment-300/70 bg-parchment-100 px-3 py-1 text-xs font-medium text-ink-600">
          {generationLabel}
        </span>
      </motion.div>

      {entry.generation.provider === "ollama" ? (
        <motion.div
          initial={{ opacity: 0 }}
          animate={{ opacity: revealStage >= 2 ? 1 : 0 }}
          transition={{ duration: 0.24 }}
          className="mt-4 max-w-2xl"
        >
          <p className="text-xs text-ink-500">
            Local AI is used only when writing your Katha, then released after generation.
          </p>
          {diag ? (
            <p className="mt-1 text-xs text-ink-500">
              Evidence used: {diag.selectedCommits ?? 0} commits across {diag.repoCount ?? repoCount}{" "}
              repos ·{" "}
              {(typeof diag.durationMs === "number" ? diag.durationMs / 1000 : 0).toFixed(1)}s
            </p>
          ) : null}
        </motion.div>
      ) : null}

      <motion.div
        initial={{ opacity: 0, y: 10 }}
        animate={{ opacity: revealStage >= 3 ? 1 : 0, y: revealStage >= 3 ? 0 : 10 }}
        transition={{ duration: 0.28 }}
        className="mt-8 border-t border-parchment-200/80 pt-8"
      >
        <p className="font-sans text-xs font-semibold uppercase tracking-wider text-ink-400">
          Opening
        </p>
        <p
          className={`mt-3 max-w-3xl font-sans leading-[1.65] text-ink-700 first-letter:float-left first-letter:mr-2 first-letter:mt-1 first-letter:font-serif first-letter:text-5xl first-letter:font-semibold first-letter:leading-none first-letter:text-accent-600 ${focusMode ? "text-lg" : "text-base"}`}
        >
          {highlightedNarrative}
        </p>
      </motion.div>
    </motion.header>
  );
}
