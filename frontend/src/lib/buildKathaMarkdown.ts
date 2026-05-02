import type { KathaEntry } from "../types";
import { fragmentProjectDisplayName, joinFragmentDetails, threadOverlapsMainChapter } from "./fragmentDisplay";

export function buildKathaMarkdown(entry: KathaEntry): string {
  const lines: string[] = [];
  lines.push(`# ${entry.chapter.title}`);
  const rl = entry.range.label?.trim();
  if (rl) {
    lines.push("", rl);
  } else if (entry.range.from && entry.range.to) {
    lines.push("", `${entry.range.from} – ${entry.range.to}`);
  }
  lines.push("", `*${entry.generation.provider} · ${entry.generation.modelName}*`, "");
  if (entry.chapter.openingLine?.trim()) {
    lines.push(entry.chapter.openingLine.trim(), "");
  }
  for (const p of entry.chapter.body) {
    const t = p.trim();
    if (t) lines.push(t, "");
  }
  if (entry.chapter.tags.length) {
    lines.push("**Tags:** " + entry.chapter.tags.join(", "), "");
  }
  lines.push("## Before it became a chapter", "");
  for (const f of entry.material.fragments) {
    const name = fragmentProjectDisplayName(f);
    const line = joinFragmentDetails(f.details);
    lines.push(`### ${name}`, "");
    if (f.source.trim() && f.source.trim().toLowerCase() !== name.toLowerCase()) {
      lines.push(`_${f.source.trim()}_`, "");
    }
    if (line) {
      lines.push(line, "");
    }
  }
  if (entry.material.thread.summary.trim() && !threadOverlapsMainChapter(entry)) {
    lines.push("## The shape it took", "", `*${entry.material.thread.label}*`, "", entry.material.thread.summary, "");
  }
  if (entry.chapter.closingLine?.trim()) {
    lines.push("## Line to keep", "", entry.chapter.closingLine.trim(), "");
  }
  return lines.join("\n").trim() + "\n";
}
