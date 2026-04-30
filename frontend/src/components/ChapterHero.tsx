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
  const summary = entry.activitySummary;
  const repoCount =
    typeof entry.generation.diagnostics?.repoCount === "number" &&
    entry.generation.diagnostics.repoCount > 0
      ? entry.generation.diagnostics.repoCount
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
  const openingPreview = entry.opening?.trim() ?? "";
  const hasStoryBeats = Boolean(
    entry.storyHook?.trim() &&
      entry.storyReflection?.trim() &&
      entry.storyMeaning?.trim() &&
      openingPreview.includes("\n\n"),
  );
  const openingSource = entry.opening?.trim() || entry.narrative;
  const highlightedOpening = useMemo(
    () => highlightNarrative(openingSource, themeHints),
    [openingSource, themeHints],
  );

  return (
    <motion.header
      initial="hidden"
      animate="visible"
      variants={chapterRevealVariants}
      className={`mb-8 border-b border-parchment-200/50 pb-8 ${focusMode ? "sm:pb-10" : ""}`}
    >
      <motion.p
        initial={{ opacity: 0, y: 8 }}
        animate={{ opacity: revealStage >= 1 ? 1 : 0, y: revealStage >= 1 ? 0 : 8 }}
        transition={{ duration: 0.24 }}
        className="font-sans text-[11px] font-medium uppercase tracking-[0.14em] text-ink-400"
      >
        {eyebrow}
        {rangeLabel ? ` · ${rangeLabel}` : ""}
      </motion.p>

      <motion.h2
        initial={{ opacity: 0, y: 12 }}
        animate={{ opacity: revealStage >= 1 ? 1 : 0, y: revealStage >= 1 ? 0 : 12 }}
        transition={{ duration: 0.3 }}
        className={`mt-4 font-serif font-semibold leading-[1.12] tracking-tight text-ink-900 ${focusMode ? "text-4xl sm:text-5xl lg:text-6xl" : "text-4xl sm:text-5xl lg:text-[2.75rem]"}`}
      >
        {entry.title}
      </motion.h2>

      <motion.div
        initial={{ opacity: 0, y: 10 }}
        animate={{ opacity: revealStage >= 2 ? 1 : 0, y: revealStage >= 2 ? 0 : 10 }}
        transition={{ duration: 0.28 }}
        className={`mt-6 max-w-3xl whitespace-pre-line font-sans leading-[1.75] text-ink-800 ${focusMode ? "text-xl" : "text-lg sm:text-[1.125rem]"}`}
      >
        {highlightedOpening}
      </motion.div>

      {!hasStoryBeats && entry.narrativeSummary ? (
        <motion.p
          initial={{ opacity: 0, y: 8 }}
          animate={{ opacity: revealStage >= 2 ? 1 : 0, y: revealStage >= 2 ? 0 : 8 }}
          transition={{ duration: 0.28 }}
          className={`mt-6 max-w-3xl font-sans leading-relaxed text-ink-700/95 ${focusMode ? "text-base" : "text-[0.98rem]"}`}
        >
          {entry.narrativeSummary}
        </motion.p>
      ) : null}

      {!hasStoryBeats ? (
        <motion.p
          initial={{ opacity: 0, y: 6 }}
          animate={{ opacity: revealStage >= 2 ? 1 : 0, y: revealStage >= 2 ? 0 : 6 }}
          transition={{ duration: 0.24 }}
          className={`mt-6 max-w-2xl font-sans leading-relaxed text-ink-600/90 ${focusMode ? "text-base" : "text-[0.95rem]"}`}
        >
          {entry.summary}
        </motion.p>
      ) : null}

      {uniqueThemes.length > 0 ? (
        <motion.div
          initial={{ opacity: 0 }}
          animate={{ opacity: revealStage >= 2 ? 1 : 0 }}
          transition={{ duration: 0.24 }}
          className="mt-6 flex flex-wrap gap-2"
        >
          {uniqueThemes.map((t) => (
            <span
              key={t}
              className="inline-flex items-center rounded-full bg-parchment-200/45 px-3 py-1 text-xs font-medium text-ink-600"
            >
              {t}
            </span>
          ))}
        </motion.div>
      ) : null}

      {summary ? (
        <motion.div
          initial={{ opacity: 0 }}
          animate={{ opacity: revealStage >= 3 ? 1 : 0 }}
          transition={{ duration: 0.24 }}
          className="mt-8 font-sans text-ink-500"
        >
          <details className="group">
          <summary className="cursor-pointer text-xs font-medium text-ink-400 hover:text-ink-500">
            Snapshot from GitHub
          </summary>
          <div className="mt-3 space-y-2 text-xs leading-relaxed text-ink-500">
            <p>
              {summary.commitCount} commit{summary.commitCount === 1 ? "" : "s"} ·{" "}
              {summary.pullRequestCount} pull request{summary.pullRequestCount === 1 ? "" : "s"} ·{" "}
              {summary.issueCount} issue{summary.issueCount === 1 ? "" : "s"} ·{" "}
              {summary.repositoryCount} repositor{summary.repositoryCount === 1 ? "y" : "ies"}
            </p>
            {summary.pullRequestCount === 0 && summary.issueCount === 0 ? (
              <p className="text-ink-400">This chapter draws mainly from commit activity.</p>
            ) : null}
            {summary.skippedRepoCount > 0 ? (
              <pre className="max-h-32 overflow-auto rounded-xl border border-parchment-200/60 bg-parchment-50/80 p-3 text-[11px] leading-relaxed text-ink-600">
                {summary.details?.trim()
                  ? summary.details
                  : summary.skippedRepoDetails?.length
                    ? summary.skippedRepoDetails.join("\n")
                    : "No additional detail was recorded for skipped repositories."}
              </pre>
            ) : null}
          </div>
          </details>
        </motion.div>
      ) : (
        <motion.div
          initial={{ opacity: 0 }}
          animate={{ opacity: revealStage >= 3 ? 1 : 0 }}
          transition={{ duration: 0.24 }}
          className="mt-8 font-sans text-ink-500"
        >
          <details className="group">
          <summary className="cursor-pointer text-xs font-medium text-ink-400 hover:text-ink-500">
            How this chapter was written
          </summary>
          <div className="mt-3 space-y-1 text-xs leading-relaxed text-ink-500">
            {activityCount > 0 ? (
              <p>
                {activityCount} activit{activityCount === 1 ? "y" : "ies"} traced · {repoCount}{" "}
                repositor{repoCount === 1 ? "y" : "ies"}
              </p>
            ) : (
              <p>
                {repoCount} repositor{repoCount === 1 ? "y" : "ies"}
              </p>
            )}
            {entry.generation.provider === "ollama" ? (
              <p className="text-ink-400">
                Drafted with local AI ({entry.generation.modelName || "qwen2.5:7b"}), then released.
              </p>
            ) : (
              <p className="text-ink-400">Development mode generation.</p>
            )}
          </div>
          </details>
        </motion.div>
      )}
    </motion.header>
  );
}
