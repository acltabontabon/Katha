import { format, isValid, parseISO } from "date-fns";
import type { KathaEntry } from "../types";

function formatRange(fromIso: string, toIso: string): string {
  const from = parseISO(fromIso);
  const to = parseISO(toIso);
  if (!isValid(from) || !isValid(to)) return "";
  return `${format(from, "MMM d, yyyy")} – ${format(to, "MMM d, yyyy")}`;
}

function formatTopProject(project: KathaEntry["topProjects"][0]): string {
  const narrative = project.summary || project.whatHappened || project.whyItMattered;
  if (narrative) {
    return `${project.repo} — ${narrative}`;
  }
  return project.repo;
}

export function buildKathaMarkdown(entry: KathaEntry): string {
  const lines: string[] = [];
  lines.push(`# ${entry.title}`);
  lines.push("");
  lines.push(`*${formatRange(entry.range.from, entry.range.to)}*`);
  lines.push("");
  if (entry.generation?.provider === "ollama") {
    lines.push(`Generated with Ollama (${entry.generation.modelName || "qwen2.5:7b"})`);
  } else {
    lines.push(`Generated with Katha (${entry.generation?.modelName || "local"})`);
  }
  lines.push("");
  const openingText = entry.opening?.trim() ?? "";
  const hasStoryBeats = Boolean(
    entry.storyHook?.trim() &&
      entry.storyReflection?.trim() &&
      entry.storyMeaning?.trim() &&
      openingText.includes("\n\n"),
  );
  if (!hasStoryBeats) {
    lines.push(entry.summary);
    lines.push("");
  }
  if (!hasStoryBeats && entry.narrativeSummary?.trim()) {
    lines.push("## Narrative");
    lines.push("");
    lines.push(entry.narrativeSummary.trim());
    lines.push("");
  }
  lines.push(hasStoryBeats ? "## Intro" : "## Opening");
  lines.push("");
  lines.push(entry.opening?.trim() || entry.narrative);
  lines.push("");

  const topProjects = entry.topProjects.map(formatTopProject).filter(Boolean);
  if (topProjects.length) {
    lines.push("## Where most of the work happened");
    lines.push("");
    for (const item of topProjects) {
      lines.push(`- ${item}`);
    }
    lines.push("");
  }

  const sections: [string, string[]][] = [
    ["Highlights", entry.keyMoments],
    ["What got unblocked", entry.problemsSolved],
    ["What slowed things down", entry.frictionPoints],
    ["What changed how you think", entry.learnings],
    ["Notes for later", entry.performanceReviewNotes],
    ["What might come next", entry.nextChapter?.length ? entry.nextChapter : []],
  ];
  for (const [h, items] of sections) {
    if (!items.length) continue;
    lines.push(`## ${h}`);
    lines.push("");
    for (const item of items) {
      lines.push(`- ${item}`);
    }
    lines.push("");
  }
  return lines.join("\n").trim();
}
