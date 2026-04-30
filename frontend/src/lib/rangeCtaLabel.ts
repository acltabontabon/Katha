import type { RangePreset } from "../types";

function parseLocalDate(isoDate: string): Date | null {
  if (!isoDate) return null;
  const d = new Date(`${isoDate}T12:00:00`);
  return Number.isNaN(d.getTime()) ? null : d;
}

function formatShortMd(isoDate: string, includeYear: boolean): string {
  const d = parseLocalDate(isoDate);
  if (!d) return "";
  return new Intl.DateTimeFormat("en-US", {
    month: "short",
    day: "numeric",
    ...(includeYear ? { year: "numeric" } : {}),
  }).format(d);
}

/** Short phrase used after "Generate Katha for …" on the primary CTA. */
export function rangePhraseForCta(
  preset: RangePreset,
  customFrom: string,
  customTo: string,
): string {
  switch (preset) {
    case "weekly":
      return "This Week";
    case "monthly":
      return "This Month";
    case "ytd":
      return "This Year";
    case "custom": {
      const df = parseLocalDate(customFrom);
      const dt = parseLocalDate(customTo);
      if (df && dt) {
        const crossYear = df.getFullYear() !== dt.getFullYear();
        const a = formatShortMd(customFrom, crossYear);
        const b = formatShortMd(customTo, crossYear);
        if (a && b) return `${a} – ${b}`;
      }
      return "Custom Range";
    }
    default:
      return "This Week";
  }
}
