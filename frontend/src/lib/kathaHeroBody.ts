import type { KathaEntry } from "../types";

function normalizeParagraph(s: string): string {
  return s.trim().replace(/\s+/g, " ");
}

/** Client-side duplicate guard (legacy entries without storyParagraphs). */
export function dedupeStoryParagraphs(paragraphs: string[]): string[] {
  const out: string[] = [];
  for (const p of paragraphs) {
    const t = normalizeParagraph(p);
    if (!t) continue;
    let dup = false;
    for (const k of out) {
      if (normalizeParagraph(k) === t) {
        dup = true;
        break;
      }
    }
    if (!dup) out.push(t);
  }
  return out;
}

function splitOpeningParagraphs(opening: string | undefined): string[] {
  if (!opening?.trim()) return [];
  return opening
    .split(/\n\n+/)
    .map((s) => s.trim())
    .filter(Boolean);
}

/** Canonical hero body: prefer server storyParagraphs; else split opening. */
export function getKathaHeroParagraphs(entry: KathaEntry): string[] {
  const raw =
    entry.storyParagraphs && entry.storyParagraphs.length > 0
      ? entry.storyParagraphs
      : splitOpeningParagraphs(entry.opening);
  return dedupeStoryParagraphs(raw);
}
