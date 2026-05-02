import type { KathaEntry, MaterialFragment } from "../types";
import { fragmentProjectDisplayName, lineJaccardSimilarity, threadOverlapsMainChapter } from "./fragmentDisplay";

/** Mirrors `domain.FieldNoteMaxSpan` in Go (72h). */
export const FIELD_NOTE_MAX_MS = 72 * 60 * 60 * 1000;

export type PostStoryWritingMode = "field_note" | "chapter" | "monthly_arc" | "year_to_date";

export function deriveWritingMode(entry: KathaEntry): PostStoryWritingMode {
  const preset = entry.range.preset;
  if (preset === "monthly") return "monthly_arc";
  if (preset === "ytd") return "year_to_date";
  if (preset === "weekly") return "chapter";
  const from = Date.parse(entry.range.from);
  const to = Date.parse(entry.range.to);
  if (!Number.isFinite(from) || !Number.isFinite(to) || to < from) return "chapter";
  if (to - from <= FIELD_NOTE_MAX_MS) return "field_note";
  return "chapter";
}

function chapterPlainText(entry: KathaEntry): string {
  return [entry.chapter.title, entry.chapter.openingLine, ...entry.chapter.body].join(" ").trim();
}

function sentenceCount(summary: string): number {
  const t = summary.trim();
  if (!t) return 0;
  return t
    .split(/[.!?]+/)
    .map((p) => p.trim())
    .filter(Boolean).length;
}

function startsLikeSentence(s: string): boolean {
  const t = s.trim();
  if (!t) return false;
  const c0 = t[0];
  if (c0 === '"') {
    const rest = t.slice(1).trimStart();
    return rest.length > 0 && /[A-Z]/.test(rest[0] ?? "");
  }
  return /[A-Z]/.test(c0);
}

const PLACEHOLDER_SUBSTRINGS = ["replaces this block", "these slips are factual"];

const GENERIC_THREAD_PHRASES = [
  "no single headline",
  "quiet work",
  "laying the groundwork",
  "piece by piece",
  "work in motion",
  "threads across",
];

const PROPER_TOKEN: Record<string, string> = {
  github: "GitHub",
  gitlab: "GitLab",
  katha: "Katha",
  ollama: "Ollama",
  json: "JSON",
  ui: "UI",
  api: "API",
  aws: "AWS",
  s3: "S3",
  sql: "SQL",
  http: "HTTP",
  https: "HTTPS",
  readme: "README",
  sftp: "SFTP",
  localstack: "LocalStack",
};

function isStrongDetail(d: string): boolean {
  const t = d.trim();
  if (!t || t.includes("...") || t.includes("…")) return false;
  const wc = t.split(/\s+/).filter(Boolean).length;
  return wc >= 2 && wc <= 4;
}

/** Fragment groups with at least one 2–4 word detail (aligned with backend fragment checks). */
export function countStrongFragmentGroups(entry: KathaEntry): number {
  return entry.material.fragments.filter((f) => f.details.some(isStrongDetail)).length;
}

/** Lowercase except known product/repo tokens (marginalia source line). */
export function humanizeFragmentSourceName(f: MaterialFragment): string | null {
  const firstDetail = f.details.map((d) => d.trim()).find((d) => isStrongDetail(d));
  const raw = firstDetail?.trim() || fragmentProjectDisplayName(f).trim();
  if (!raw) return null;
  return toSourceItemCase(raw);
}

function toSourceItemCase(phrase: string): string {
  const words = phrase.trim().split(/\s+/).filter(Boolean);
  if (words.length === 0) return "";
  return words
    .map((w) => {
      const stripped = w.replace(/^[^a-zA-Z0-9]+|[^a-zA-Z0-9]+$/g, "");
      const low = stripped.toLowerCase();
      if (PROPER_TOKEN[low]) return PROPER_TOKEN[low];
      return stripped.toLowerCase();
    })
    .join(" ");
}

function uniqueHumanizedNames(entry: KathaEntry, fragments: MaterialFragment[]): string[] {
  const seen = new Set<string>();
  const out: string[] = [];
  for (const f of fragments) {
    const n = humanizeFragmentSourceName(f);
    if (!n) continue;
    const k = n.toLowerCase();
    if (seen.has(k)) continue;
    seen.add(k);
    out.push(n);
  }
  return out;
}

function englishList(items: string[]): string {
  if (items.length === 0) return "";
  if (items.length === 1) return items[0] ?? "";
  if (items.length === 2) return `${items[0]} and ${items[1]}`;
  return `${items.slice(0, -1).join(", ")}, and ${items[items.length - 1]}`;
}

export function buildNaturalSourceLine(entry: KathaEntry): string | null {
  const names = uniqueHumanizedNames(entry, entry.material.fragments);
  if (names.length === 0) return null;
  return `Sources: ${names.join(" · ")}`;
}

/** One-line provenance for field notes (no leading “Sources:”). */
export function buildFragmentsGatheredLine(entry: KathaEntry): string | null {
  const names = uniqueHumanizedNames(entry, entry.material.fragments);
  if (names.length === 0) return null;
  return `Fragments gathered from ${englishList(names.slice(0, 5))}.`;
}

/** Obvious model-truncated stems (word boundary; avoids broad consonant-cluster false positives). */
function hasSuspiciousTruncation(text: string): boolean {
  return /\b(?:bootstr|reposit|implem|transp)\b/i.test(text);
}

function isCatalogOrTitleSpam(s: string): boolean {
  const t = s.trim();
  const parts = t.split(/\s*·\s*/).map((p) => p.trim()).filter(Boolean);
  if (parts.length >= 3) {
    const titled = parts.filter((p) => {
      const ws = p.split(/\s+/).filter(Boolean);
      if (ws.length === 0) return false;
      const caps = ws.filter((x) => /^[A-Z][a-z]+$/.test(x)).length;
      return caps >= Math.max(1, ws.length * 0.55) && ws.length <= 6;
    });
    if (titled.length >= 3) return true;
  }
  const dotCount = (t.match(/·/g) ?? []).length;
  if (dotCount >= 3) return true;
  return false;
}

/** True when `thread.label` looks like stacked UI labels (never show as heading). */
export function threadLabelLooksLikeCatalog(label: string): boolean {
  return isCatalogOrTitleSpam(label);
}

export function validateInterpretation(entry: KathaEntry, summary: string): boolean {
  const t = summary.trim();
  if (!t) return false;
  const low = t.toLowerCase();
  for (const p of PLACEHOLDER_SUBSTRINGS) {
    if (low.includes(p)) return false;
  }
  for (const g of GENERIC_THREAD_PHRASES) {
    if (low.includes(g)) return false;
  }
  if (isCatalogOrTitleSpam(t)) return false;
  if (hasSuspiciousTruncation(t)) return false;
  if (!startsLikeSentence(t)) return false;
  const last = t.replace(/\s+$/, "").slice(-1);
  if (!/[.?!]/.test(last)) return false;
  const sc = sentenceCount(t);
  if (sc < 1 || sc > 2) return false;
  const chapter = chapterPlainText(entry);
  if (chapter && lineJaccardSimilarity(chapter, t) > 0.52) return false;
  return true;
}

export function buildFallbackInterpretation(entry: KathaEntry): string | null {
  const chapter = chapterPlainText(entry);
  const strong = entry.material.fragments.filter((f) => f.details.some(isStrongDetail));
  let names = uniqueHumanizedNames(entry, strong);
  if (names.length < 2) {
    names = uniqueHumanizedNames(entry, entry.material.fragments);
  }
  if (names.length < 2) return null;
  const onlyGeneric =
    names.length === 2 &&
    names.every((n) => {
      const low = n.toLowerCase();
      return low === "small steady edits" || low.length < 3;
    });
  if (onlyGeneric) return null;
  const sentence = `The work kept circling around ${englishList(names.slice(0, 4))}.`;
  if (chapter && lineJaccardSimilarity(chapter, sentence) > 0.52) return null;
  return sentence;
}

/** Resolved thread text for “What Katha noticed” (validated summary or deterministic fallback). */
export function resolveNoticeInterpretation(entry: KathaEntry): { text: string | null; usedFallback: boolean } {
  const summary = entry.material.thread.summary.trim();
  if (validateInterpretation(entry, summary) && !threadOverlapsMainChapter(entry)) {
    return { text: summary, usedFallback: false };
  }
  const fb = buildFallbackInterpretation(entry);
  if (fb) return { text: fb, usedFallback: true };
  return { text: null, usedFallback: false };
}

/** Whether field-note mode may show the legacy bulky fragment + shape cards. */
export function fieldNoteShowBulkyPostStory(entry: KathaEntry): boolean {
  const summary = entry.material.thread.summary.trim();
  return (
    countStrongFragmentGroups(entry) >= 2 &&
    validateInterpretation(entry, summary) &&
    !threadOverlapsMainChapter(entry)
  );
}
