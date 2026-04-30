import { motion } from "framer-motion";
import {
  AlertTriangle,
  BadgeCheck,
  CheckCircle2,
  Compass,
  FolderKanban,
  Lightbulb,
  Sparkles,
} from "lucide-react";
import type { KathaEntry } from "../types";
import { StorySectionCard } from "./StorySectionCard";
import { cardContainerVariants } from "../lib/motionPresets";

type Props = {
  entry: KathaEntry;
  revealStage?: number;
  focusMode?: boolean;
};

function dedupeLines(lines: string[]): string[] {
  const seen = new Set<string>();
  const out: string[] = [];
  for (const line of lines) {
    const t = line.trim();
    if (!t || seen.has(t)) continue;
    seen.add(t);
    out.push(t);
  }
  return out;
}

export function StorySections({ entry, revealStage = 4, focusMode = false }: Props) {
  const showSections = revealStage >= 4;
  const topProjectItems = entry.topProjects.map((project) => {
    const lines: string[] = [project.repo];
    const narrative = project.summary || project.whatHappened || project.whyItMattered;
    if (narrative) {
      lines.push(narrative);
    }
    return lines.join("\n");
  });

  const highlightItems = dedupeLines(entry.keyMoments);

  return (
    <motion.div
      variants={cardContainerVariants}
      initial="hidden"
      animate={showSections ? "visible" : "hidden"}
      className={`grid gap-6 ${focusMode ? "sm:grid-cols-1" : "sm:grid-cols-2"}`}
    >
      <StorySectionCard
        title="Where most of the work happened"
        items={topProjectItems}
        icon={FolderKanban}
        accentClass="text-indigo-600"
        iconWrapClass="bg-indigo-100/80 ring-1 ring-indigo-200/50"
        visibleCount={3}
        variant="journal"
      />
      <StorySectionCard
        title="Highlights"
        items={highlightItems}
        icon={Sparkles}
        accentClass="text-amber-600"
        iconWrapClass="bg-amber-100/80 ring-1 ring-amber-200/50"
        visibleCount={3}
        variant="journal"
      />
      <StorySectionCard
        title="What got unblocked"
        items={entry.problemsSolved}
        icon={CheckCircle2}
        accentClass="text-emerald-600"
        iconWrapClass="bg-emerald-100/80 ring-1 ring-emerald-200/50"
        visibleCount={3}
        variant="journal"
      />
      <StorySectionCard
        title="What slowed things down"
        items={entry.frictionPoints}
        icon={AlertTriangle}
        accentClass="text-rose-600"
        iconWrapClass="bg-rose-100/80 ring-1 ring-rose-200/50"
        visibleCount={3}
        variant="journal"
      />
      <StorySectionCard
        title="What changed how you think"
        items={entry.learnings}
        icon={Lightbulb}
        accentClass="text-sky-600"
        iconWrapClass="bg-sky-100/80 ring-1 ring-sky-200/50"
        visibleCount={3}
        variant="journal"
      />
      <StorySectionCard
        title="Notes for later"
        items={entry.performanceReviewNotes}
        icon={BadgeCheck}
        accentClass="text-violet-600"
        iconWrapClass="bg-violet-100/80 ring-1 ring-violet-200/50"
        visibleCount={3}
        variant="journal"
      />
      <StorySectionCard
        title="What might come next"
        items={entry.nextChapter ?? []}
        icon={Compass}
        accentClass="text-accent-600"
        iconWrapClass="bg-accent-200/45 ring-1 ring-accent-200/70"
        visibleCount={3}
        variant="journal"
      />
    </motion.div>
  );
}
