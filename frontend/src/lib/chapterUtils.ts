import type { ChapterSummary, RangePreset } from "../types";

/** Oldest-first index of this chapter among saved summaries (for archival display). */
export function archiveChapterPlacing(
  summaries: ChapterSummary[],
  activeId: string,
): { index: number; total: number } | null {
  if (summaries.length === 0) return null;
  const sorted = [...summaries].sort(
    (a, b) => new Date(a.createdAt).getTime() - new Date(b.createdAt).getTime(),
  );
  const idx = sorted.findIndex((s) => s.id === activeId);
  if (idx < 0) return null;
  return { index: idx + 1, total: sorted.length };
}

/** Roman numeral for chapter markers (I–XXXIX). */
export function toRomanNumeral(n: number): string {
  if (n < 1) return "I";
  if (n > 39) return String(n);
  const tens = ["", "X", "XX", "XXX"];
  const ones = ["", "I", "II", "III", "IV", "V", "VI", "VII", "VIII", "IX"];
  return tens[Math.floor(n / 10)] + ones[n % 10];
}

export function presetEyebrow(preset: RangePreset): string {
  switch (preset) {
    case "weekly":
      return "This week";
    case "monthly":
      return "This month";
    case "ytd":
      return "Year to date";
    case "custom":
      return "Custom range";
    default:
      return "Chapter";
  }
}
