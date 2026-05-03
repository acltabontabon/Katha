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

/** Editorial chip label for one end of a custom range (e.g. "May 1" or "Jan 4, 2025"). */
export function formatCustomChipLabel(iso: string, pairIso: string): string {
  const d = parseLocalDate(iso);
  if (!d) return "";
  const o = pairIso ? parseLocalDate(pairIso) : null;
  const nowY = new Date().getFullYear();
  const includeYear =
    d.getFullYear() !== nowY || (o != null && o.getFullYear() !== d.getFullYear());
  return formatShortMd(iso, includeYear);
}

/** Full manuscript-style range, e.g. "Jan 1, 2026 - Jan 31, 2026". Partial dates use an ellipsis. */
export function formatManuscriptChapterRange(fromISO: string, toISO: string): string {
  const dFrom = parseLocalDate(fromISO);
  const dTo = parseLocalDate(toISO);
  const fmt = (d: Date | null) =>
    d == null
      ? ""
      : new Intl.DateTimeFormat("en-US", {
          month: "short",
          day: "numeric",
          year: "numeric",
        }).format(d);
  const a = fmt(dFrom);
  const b = fmt(dTo);
  if (a && b) return `${a} - ${b}`;
  if (a) return `${a} - …`;
  if (b) return `… - ${b}`;
  return "";
}

/** Pill label for the hero custom range control (editorial, with arrow). */
export function formatNarrativeCustomPill(fromISO: string, toISO: string): string {
  const a = fromISO ? formatCustomChipLabel(fromISO, toISO) : "";
  const b = toISO ? formatCustomChipLabel(toISO, fromISO) : "";
  if (a && b) return `${a} → ${b}`;
  if (a) return `${a} → …`;
  if (b) return `… → ${b}`;
  return "Choose dates";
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
      const a = formatCustomChipLabel(customFrom, customTo);
      const b = formatCustomChipLabel(customTo, customFrom);
      if (a && b) return `${a} – ${b}`;
      return "Custom Range";
    }
    default:
      return "This Week";
  }
}
