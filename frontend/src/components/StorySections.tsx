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
import type { LucideIcon } from "lucide-react";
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

type JournalCardDef = {
  key: string;
  title: string;
  items: string[];
  icon: LucideIcon;
  accentClass: string;
  iconWrapClass: string;
  visibleCount: number;
  footer?: string;
};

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

  const rollup = entry.otherRepositoriesSummary;
  const workCardFooter =
    rollup && rollup.count > 0
      ? rollup.summary?.trim() ||
        `Plus ${rollup.count} smaller repositor${rollup.count === 1 ? "y" : "ies"} with lighter activity.`
      : undefined;

  const highlightItems = dedupeLines(entry.keyMoments);

  const primaryDefs: JournalCardDef[] = [
    {
      key: "work",
      title: "Where most of the work happened",
      items: topProjectItems,
      icon: FolderKanban,
      accentClass: "text-indigo-600",
      iconWrapClass: "bg-indigo-100/80 ring-1 ring-indigo-200/50",
      visibleCount: 3,
      footer: workCardFooter,
    },
    {
      key: "highlights",
      title: "Highlights",
      items: highlightItems,
      icon: Sparkles,
      accentClass: "text-amber-600",
      iconWrapClass: "bg-amber-100/80 ring-1 ring-amber-200/50",
      visibleCount: 3,
    },
    {
      key: "unblocked",
      title: "What got unblocked",
      items: entry.problemsSolved,
      icon: CheckCircle2,
      accentClass: "text-emerald-600",
      iconWrapClass: "bg-emerald-100/80 ring-1 ring-emerald-200/50",
      visibleCount: 2,
    },
    {
      key: "think",
      title: "What changed how you think",
      items: entry.learnings,
      icon: Lightbulb,
      accentClass: "text-sky-600",
      iconWrapClass: "bg-sky-100/80 ring-1 ring-sky-200/50",
      visibleCount: 2,
    },
  ];

  const shortNote = entry.storyType === "short_note";
  const filledPrimary = primaryDefs.filter(
    (c) => c.items.some((x) => x.trim().length > 0) || (c.footer?.trim().length ?? 0) > 0,
  );
  const primaryCards = shortNote ? filledPrimary : filledPrimary.slice(0, 4);

  const moreDefs: JournalCardDef[] = [
    {
      key: "friction",
      title: "What slowed things down",
      items: entry.frictionPoints,
      icon: AlertTriangle,
      accentClass: "text-rose-600",
      iconWrapClass: "bg-rose-100/80 ring-1 ring-rose-200/50",
      visibleCount: 3,
    },
    {
      key: "notes",
      title: "Notes for later",
      items: entry.performanceReviewNotes,
      icon: BadgeCheck,
      accentClass: "text-violet-600",
      iconWrapClass: "bg-violet-100/80 ring-1 ring-violet-200/50",
      visibleCount: 3,
    },
    {
      key: "next",
      title: "What might come next",
      items: entry.nextChapter ?? [],
      icon: Compass,
      accentClass: "text-accent-600",
      iconWrapClass: "bg-accent-200/45 ring-1 ring-accent-200/70",
      visibleCount: 3,
    },
  ];
  const moreCards = moreDefs.filter((c) => c.items.some((x) => x.trim().length > 0));

  const gridCols = focusMode ? "grid-cols-1" : "sm:grid-cols-2";
  const balanceThree =
    !focusMode && primaryCards.length === 3
      ? "[&>article:last-child]:sm:col-span-2 [&>article:last-child]:sm:mx-auto [&>article:last-child]:sm:max-w-2xl"
      : "";

  return (
    <div className="space-y-6">
      <motion.div
        variants={cardContainerVariants}
        initial="hidden"
        animate={showSections ? "visible" : "hidden"}
        className={`grid gap-6 ${gridCols} ${balanceThree}`}
      >
        {primaryCards.map((c) => (
          <StorySectionCard
            key={c.key}
            title={c.title}
            items={c.items}
            icon={c.icon}
            accentClass={c.accentClass}
            iconWrapClass={c.iconWrapClass}
            visibleCount={c.visibleCount}
            variant="journal"
            footer={c.footer}
          />
        ))}
      </motion.div>

      {moreCards.length > 0 ? (
        <details className="rounded-2xl border border-parchment-200/50 bg-parchment-50/30 px-4 py-3 sm:px-5">
          <summary className="cursor-pointer list-none font-sans text-sm font-medium text-ink-800 marker:hidden [&::-webkit-details-marker]:hidden">
            <span className="underline decoration-parchment-400/80 decoration-1 underline-offset-4">
              More notes
            </span>
          </summary>
          <motion.div
            variants={cardContainerVariants}
            initial="hidden"
            animate={showSections ? "visible" : "hidden"}
            className={`mt-4 grid gap-6 ${gridCols}`}
          >
            {moreCards.map((c) => (
              <StorySectionCard
                key={c.key}
                title={c.title}
                items={c.items}
                icon={c.icon}
                accentClass={c.accentClass}
                iconWrapClass={c.iconWrapClass}
                visibleCount={c.visibleCount}
                variant="journal"
              />
            ))}
          </motion.div>
        </details>
      ) : null}
    </div>
  );
}
