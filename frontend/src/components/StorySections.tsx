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
    const themes = project.themes.length ? ` Themes: ${project.themes.join(", ")}.` : "";
    return `${project.repo} (${project.activityCount} activities): ${project.summary}${themes}`;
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
      />
      <StorySectionCard
        title="Key moments"
        items={entry.keyMoments}
        icon={Sparkles}
        accentClass="text-amber-600"
        iconWrapClass="bg-amber-100/90 ring-1 ring-amber-200/60"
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
        items={entry.nextChapter ? [entry.nextChapter] : []}
        icon={Compass}
        accentClass="text-accent-600"
        iconWrapClass="bg-accent-200/50 ring-1 ring-accent-200/80"
      />
    </motion.div>
  );
}
