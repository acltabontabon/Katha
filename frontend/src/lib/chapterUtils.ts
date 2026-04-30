import type { RangePreset } from "../types";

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

/** Parses "Chapter of {theme}: ..." title from the template generator. */
export function themeFromTitle(title: string): string | undefined {
  const m = /^Chapter of\s+(.+?):/i.exec(title.trim());
  return m?.[1]?.trim();
}
