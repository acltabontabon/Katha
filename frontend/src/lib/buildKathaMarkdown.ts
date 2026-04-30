import { format, isValid, parseISO } from "date-fns";
import type { KathaEntry } from "../types";

function formatRange(fromIso: string, toIso: string): string {
  const from = parseISO(fromIso);
  const to = parseISO(toIso);
  if (!isValid(from) || !isValid(to)) return "";
  return `${format(from, "MMM d, yyyy")} – ${format(to, "MMM d, yyyy")}`;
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
  lines.push(entry.summary);
  lines.push("");
  if (entry.narrativeSummary?.trim()) {
    lines.push("## Narrative summary");
    lines.push("");
    lines.push(entry.narrativeSummary.trim());
    lines.push("");
  }
  lines.push("## Opening");
  lines.push("");
  lines.push(entry.opening?.trim() || entry.narrative);
  lines.push("");
  const sections: [string, string[]][] = [
    ["Key moments", entry.keyMoments],
    ["Problems solved", entry.problemsSolved],
    ["Friction points", entry.frictionPoints],
    ["Learnings", entry.learnings],
    ["Performance review notes", entry.performanceReviewNotes],
    ["Next chapter", entry.nextChapter?.length ? entry.nextChapter : []],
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
