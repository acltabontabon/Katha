import type { KathaEntry } from "../types";
import { resolveCarryForwardView } from "./carryForwardView";
import {
  buildFragmentsGatheredLine,
  deriveWritingMode,
  humanizeFragmentSourceName,
} from "./postStory";
import { fragmentProjectDisplayName, joinFragmentDetails } from "./fragmentDisplay";

function pushFragmentSections(lines: string[], entry: KathaEntry): void {
  for (const f of entry.material.fragments) {
    const has = f.details.some((d) => d.trim() !== "") || f.source.trim() !== "";
    if (!has) continue;
    const name = humanizeFragmentSourceName(f) ?? fragmentProjectDisplayName(f);
    const line = joinFragmentDetails(f.details);
    lines.push(`### ${name}`, "");
    if (f.source.trim() && f.source.trim().toLowerCase() !== name.toLowerCase()) {
      lines.push(`_${f.source.trim()}_`, "");
    }
    if (line) {
      lines.push(line, "");
    }
  }
}

function pushCarryForwardMarkdown(lines: string[], entry: KathaEntry): void {
  const mode = deriveWritingMode(entry);
  const v = resolveCarryForwardView(entry, mode);
  if (!v?.summary) return;
  lines.push("## Worth carrying forward", "");
  lines.push("### In plain words", "", v.summary, "");

  if (v.evidence.length > 0) {
    lines.push("### What backed it up", "");
    for (const g of v.evidence) {
      lines.push(g.label, "");
      if (g.items.length > 0) {
        lines.push(g.items.join(" · "), "");
      }
    }
  }
  if (v.nextThread) {
    lines.push("### Next thread", "", v.nextThread, "");
  }
  if (v.takeaway) {
    lines.push("### What became clearer", "", v.takeaway, "");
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
  const gathered = buildFragmentsGatheredLine(entry);

  if (resolveCarryForwardView(entry, mode)) {
    pushCarryForwardMarkdown(lines, entry);
  } else if (mode === "field_note") {
    if (gathered) {
      lines.push("## Fragments gathered", "", gathered, "");
    }
    if (entry.material.fragments.some((f) => f.details.some((d) => d.trim() !== "") || f.source.trim() !== "")) {
      lines.push("## Source fragments", "");
      pushFragmentSections(lines, entry);
    }
  }

  if (entry.chapter.closingLine?.trim()) {
    lines.push("## Line to keep", "", entry.chapter.closingLine.trim(), "");
  }
  return lines.join("\n").trim() + "\n";
}
