import { format, isValid, parseISO } from "date-fns";
import type { KathaEntry } from "../types";
import { getKathaHeroParagraphs } from "./kathaHeroBody";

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
    lines.push(`Generated with Ollama (${entry.generation.modelName || "qwen3:8b"})`);
  } else {
    lines.push(`Generated with Katha (${entry.generation?.modelName || "local"})`);
  }
  lines.push("");
  const bodyParas = getKathaHeroParagraphs(entry);
  const bodyText = bodyParas.join("\n\n") || entry.opening?.trim() || entry.narrative || "";
  lines.push("## Story");
  lines.push("");
  lines.push(bodyText);
  lines.push("");

  const topProjects = entry.topProjects.map(formatTopProject).filter(Boolean);
  const rollup = entry.otherRepositoriesSummary;
  const rollupLine =
    rollup && rollup.count > 0
      ? rollup.summary?.trim() ||
        `Plus ${rollup.count} smaller repositor${rollup.count === 1 ? "y" : "ies"} with lighter activity.`
      : "";
  if (topProjects.length || rollupLine) {
    lines.push("## Where most of the work happened");
    lines.push("");
    for (const item of topProjects) {
      lines.push(`- ${item}`);
    }
    if (rollupLine) {
      lines.push("");
      lines.push(rollupLine);
    }
    lines.push("");
  }

  const sections: [string, string[]][] = [
    ["Highlights", entry.keyMoments],
    ["What got unblocked", entry.problemsSolved],
    ["What changed how you think", entry.learnings],
    ["What slowed things down", entry.frictionPoints],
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
