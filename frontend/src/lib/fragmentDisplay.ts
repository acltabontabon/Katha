import type { KathaEntry, MaterialFragment } from "../types";

/** Primary name for a fragment group: clean project name, not full owner/repo. */
export function fragmentProjectDisplayName(f: MaterialFragment): string {
  const label = f.label?.trim();
  if (label) return label;
  const src = f.source?.trim();
  if (!src) return "";
  const parts = src.split("/");
  const last = parts[parts.length - 1]?.trim();
  return last || src;
}

export function joinFragmentDetails(details: string[], sep = " · "): string {
  return details.map((d) => d.trim()).filter(Boolean).join(sep);
}

function tokenizeForJaccard(s: string): string[] {
  return s
    .toLowerCase()
    .split(/\s+/)
    .map((w) => w.replace(/^[^a-z0-9]+|[^a-z0-9]+$/g, ""))
    .filter((w) => w.length > 0);
}

export function lineJaccardSimilarity(a: string, b: string): number {
  const ta = tokenizeForJaccard(a);
  const tb = tokenizeForJaccard(b);
  if (ta.length === 0 || tb.length === 0) return 0;
  const set = new Map<string, number>();
  for (const w of ta) {
    set.set(w, (set.get(w) ?? 0) + 1);
  }
  let inter = 0;
  for (const w of tb) {
    const c = set.get(w) ?? 0;
    if (c > 0) {
      inter++;
      set.set(w, c - 1);
    }
  }
  const union = ta.length + tb.length - inter;
  return union === 0 ? 0 : inter / union;
}

/** When true, carry-forward / thread text mostly repeats the main chapter and should be omitted where relevant. */
export function threadOverlapsMainChapter(entry: KathaEntry): boolean {
  const chapterBits = [
    entry.chapter.title,
    entry.chapter.openingLine,
    ...entry.chapter.body,
  ]
    .join(" ")
    .trim();
  const cf = entry.chapter.carryForward;
  if (cf) {
    const parts: string[] = [];
    if (cf.version === 2) {
      parts.push(
        cf.takeaway ?? "",
        cf.whatMovedForward ?? "",
        cf.whyItMattered ?? "",
        cf.whatToContinue ?? "",
        cf.oneSentence ?? "",
        cf.whatThisSays ?? "",
        ...(cf.keepGoingWith ?? []),
        ...(cf.whatMovedForwardLines ?? []),
      );
    } else {
      parts.push(
        cf.summary ?? "",
        cf.takeaway ?? "",
        cf.nextThread ?? "",
        ...(cf.talkingPoints ?? []),
      );
      for (const g of cf.evidence ?? []) {
        parts.push(g.label, ...(g.items ?? []));
      }
    }
    const extra = parts.map((s) => s.trim()).filter(Boolean).join(" ");
    if (!extra) return true;
    return lineJaccardSimilarity(chapterBits, extra) > 0.52;
  }
  const threadBits = `${entry.material.thread.label} ${entry.material.thread.summary}`.trim();
  if (!threadBits) return true;
  return lineJaccardSimilarity(chapterBits, threadBits) > 0.52;
}
