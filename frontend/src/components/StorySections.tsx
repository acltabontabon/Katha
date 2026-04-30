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

export function StorySections({ entry, revealStage = 4, focusMode = false }: Props) {
  const showSections = revealStage >= 4;
  const topProjectItems = entry.topProjects.map((project) => {
    const lines: string[] = [project.repo];
    const narrative = project.summary || project.whatHappened || project.whyItMattered;
    if (narrative) {
      lines.push(narrative);
    }
    if (project.activityCount > 0) {
      lines.push(`Evidence: ${project.activityCount} commits`);
    } else if (project.evidenceCommits?.length) {
      lines.push(`Evidence: ${project.evidenceCommits.slice(0, 2).join(" · ")}`);
    }
    return lines.join("\n");
  });

  return (
    <motion.div
      variants={cardContainerVariants}
      initial="hidden"
      animate={showSections ? "visible" : "hidden"}
      className={`grid gap-5 ${focusMode ? "sm:grid-cols-1" : "sm:grid-cols-2"}`}
    >
      <StorySectionCard
        title="Top projects"
        items={topProjectItems}
        icon={FolderKanban}
        accentClass="text-indigo-600"
        iconWrapClass="bg-indigo-100/90 ring-1 ring-indigo-200/60"
        visibleCount={6}
      />
      <StorySectionCard
        title="Key moments"
        items={entry.keyMoments}
        icon={Sparkles}
        accentClass="text-amber-600"
        iconWrapClass="bg-amber-100/90 ring-1 ring-amber-200/60"
        visibleCount={8}
      />
      <StorySectionCard
        title="Problems solved"
        items={entry.problemsSolved}
        icon={CheckCircle2}
        accentClass="text-emerald-600"
        iconWrapClass="bg-emerald-100/90 ring-1 ring-emerald-200/60"
      />
      <StorySectionCard
        title="Friction points"
        items={entry.frictionPoints}
        icon={AlertTriangle}
        accentClass="text-rose-600"
        iconWrapClass="bg-rose-100/90 ring-1 ring-rose-200/60"
      />
      <StorySectionCard
        title="Learnings"
        items={entry.learnings}
        icon={Lightbulb}
        accentClass="text-sky-600"
        iconWrapClass="bg-sky-100/90 ring-1 ring-sky-200/60"
      />
      <StorySectionCard
        title="Performance review notes"
        items={entry.performanceReviewNotes}
        icon={BadgeCheck}
        accentClass="text-violet-600"
        iconWrapClass="bg-violet-100/90 ring-1 ring-violet-200/60"
      />
      <StorySectionCard
        title="Next chapter"
        items={entry.nextChapter ?? []}
        icon={Compass}
        accentClass="text-accent-600"
        iconWrapClass="bg-accent-200/50 ring-1 ring-accent-200/80"
        visibleCount={8}
      />
    </motion.div>
  );
}
