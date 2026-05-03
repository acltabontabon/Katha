import { formatNarrativeCustomPill } from "./rangeCtaLabel";
import type { RangePreset } from "../types";

/** Short editorial line that shifts with the selected chapter range. */
export function chapterDraftLeadLine(
  preset: RangePreset,
  customFrom: string,
  customTo: string,
): string {
  switch (preset) {
    case "weekly":
      return "This week’s thread will be gathered into one quiet spread.";
    case "monthly":
      return "This month’s work will be read as a single chapter in your archive.";
    case "ytd":
      return "The year so far will be folded into one reflective pass.";
    case "custom": {
      if (!customFrom || !customTo) {
        return "Mark the dates that bound this chapter.";
      }
      const span = formatNarrativeCustomPill(customFrom, customTo).replace(" → ", " to ");
      return `From ${span}, one chapter will be drawn from your archive.`;
    }
    default:
      return "This week’s thread will be gathered into one quiet spread.";
  }
}
