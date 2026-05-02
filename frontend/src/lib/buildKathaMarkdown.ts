import type { KathaEntry } from "../types";
import { resolvePostMemoryView } from "./carryForwardView";
import { deriveWritingMode } from "./postStory";

function pushPostMemoryMarkdown(lines: string[], entry: KathaEntry): void {
  const mode = deriveWritingMode(entry);
  const v = resolvePostMemoryView(entry, mode);
  if (!v) return;
  if (v.kind === "field_note") {
    lines.push("## Takeaway", "", v.takeaway, "", "### Keep going with", "", v.keepGoingWith.join(" · "), "");
    return;
  }
  if (v.kind === "chapter") {
    lines.push("## Memory made useful", "", "### What moved forward", "", v.whatMovedForward, "");
    lines.push("### Why it mattered", "", v.whyItMattered, "");
    if (v.whatToContinue?.trim()) {
      lines.push("### What to continue", "", v.whatToContinue.trim(), "");
    }
    return;
  }
  lines.push("## Carry it forward", "", "### In one sentence", "", v.oneSentence, "");
  lines.push("### What moved forward", "");
  for (const ln of v.lines) {
    lines.push(`- ${ln}`);
  }
  if (v.whatThisSays?.trim()) {
    lines.push("", "### What this says", "", v.whatThisSays.trim(), "");
  }
  if (v.whatToContinue?.trim()) {
    lines.push("### What to continue", "", v.whatToContinue.trim(), "");
  }
}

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

  const mode = deriveWritingMode(entry);
  if (resolvePostMemoryView(entry, mode)) {
    pushPostMemoryMarkdown(lines, entry);
  }

  if (entry.chapter.closingLine?.trim()) {
    lines.push("## Line to keep", "", entry.chapter.closingLine.trim(), "");
  }
  return lines.join("\n").trim() + "\n";
}
