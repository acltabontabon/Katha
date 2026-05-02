import type { ChapterCarryForward, KathaEntry } from "../types";
import { lineJaccardSimilarity } from "./fragmentDisplay";
import type { PostStoryWritingMode } from "./postStory";

const COMMIT_PREFIX = /^(?:feat|fix|refactor|perf|docs|test|chore|build|ci|style|revert)(?:\([^)]*\))?\s*:\s*/i;

const SUMMARY_CAVEAT_SUBSTRINGS = [
  "still felt preparatory",
  "kept moving forward",
  "solid enough",
  "no single clean headline",
  "but the structure",
  "but it was",
  "but it kept",
] as const;

const EVIDENCE_LABEL_MALFORMED_RES = [
  /^team\b.*-based\b/i,
  /\bfunctionality\s+implementation\b/i,
  /\bcomponents?\s+update\b/i,
  /\bwork\s+changes\b/i,
  /^\w+\s+functionality$/i,
  /^\w+\s+implementation$/i,
];

const EVIDENCE_ITEM_LEADING_VERB =
  /^(added|ensured|checked|aligned|updated|made|implemented|refactored|introduced|created)\b/i;

const VAGUE_NEXT_THREAD =
  /local enhancements|improve the system|continue refinement|continue to refine/i;

function wordCount(s: string): number {
  return s
    .trim()
    .split(/\s+/)
    .filter((w) => w.length > 0).length;
}

function summaryHasCaveat(s: string): boolean {
  const low = s.toLowerCase();
  return SUMMARY_CAVEAT_SUBSTRINGS.some((sub) => low.includes(sub));
}

function sentenceCountSummary(s: string): number {
  return s
    .trim()
    .split(/[.!?]+/)
    .map((p) => p.trim())
    .filter((p) => p !== "").length;
}

function splitSummaryParts(s: string): string[] {
  return s
    .trim()
    .split(/[.!?]+/)
    .map((p) => p.trim())
    .filter((p) => p !== "");
}

/** Mirrors Go scrubCarryForwardSummaryInPlace for cached entries. */
export function trimSummaryCaveats(s: string): string {
  const t = s.trim();
  if (!t) return "";
  const needs = sentenceCountSummary(t) > 2 || summaryHasCaveat(t);
  if (!needs) return t;
  const parts = splitSummaryParts(t);
  if (parts.length === 0) return t;
  const kept = parts.filter((p) => !summaryHasCaveat(p));
  const chosen = kept.length > 0 ? kept.slice(0, 2) : [parts[0]];
  let out = chosen.join(". ").trim();
  if (out && !/[.!?]$/.test(out)) out += ".";
  return out;
}

function evidenceLabelMalformed(label: string): boolean {
  const t = label.trim();
  if (!t) return true;
  const wc = wordCount(t);
  if (wc < 2 || wc > 4) return true;
  return EVIDENCE_LABEL_MALFORMED_RES.some((re) => re.test(t));
}

function evidenceItemBad(item: string): boolean {
  const t = item.trim();
  if (!t) return true;
  const wc = wordCount(t);
  if (wc < 2 || wc > 5) return true;
  if (EVIDENCE_ITEM_LEADING_VERB.test(t)) return true;
  return false;
}

/** Mirrors Go carryForwardCorporateFillerRE (conservative client-side hide). */
const CORPORATE_FILLER =
  /\b(improved|enhanced|enabled|streamlined|robust|scalable|impact|stakeholders)\b|\bbetter\s+user\s+experience\b|\buser\s+experience\s+improvements?\b|\bstreamlined\s+workflows?\b|\brobust\s+and\s+scalable\b|\bstakeholder\s+impact\b|\benhanced\s+productivity\b|\bsignificant\s+improvements?\b|\boverall\s+usability\b|\breusable\s+summary\b|\bcontinuous\s+improvement\b/i;

const IDENTIFIER_FIXES: Array<[RegExp, string]> = [
  [/writing\s*tone\s*type/gi, "WritingToneType"],
  [/writingtone\s+type/gi, "WritingToneType"],
  [/writingtonetype/gi, "WritingToneType"],
  [/time\s*range\s*tabs?/gi, "TimeRangeTabs"],
  [/timerangetabs/gi, "TimeRangeTabs"],
  [/\blocalstack\b/gi, "LocalStack"],
  [/\bgithub\b/gi, "GitHub"],
  [/\bgitlab\b/gi, "GitLab"],
  [/\bollama\b/gi, "Ollama"],
  [/\bsftp\b/gi, "SFTP"],
  [/\bs3\b/gi, "S3"],
  [/\bjson\b/gi, "JSON"],
  [/\bkatha\b/gi, "Katha"],
];

/** Conservative casing fixes only; does not rewrite meaning. */
export function fixCarryForwardIdentifiers(text: string): string {
  let out = text;
  for (const [re, rep] of IDENTIFIER_FIXES) {
    out = out.replace(re, rep);
  }
  return out;
}

function hasSuspiciousTruncation(text: string): boolean {
  return /\b(?:bootstr|reposit|implem|transp)\b/i.test(text);
}

function hasCorporateFiller(text: string): boolean {
  return CORPORATE_FILLER.test(text);
}

function normalizeForDedupe(s: string): string {
  return s
    .toLowerCase()
    .replace(/[^\p{L}\p{N}\s]+/gu, " ")
    .split(/\s+/)
    .filter(Boolean)
    .join(" ");
}

function takeawayRepeatsSummary(summary: string, takeaway: string): boolean {
  const a = normalizeForDedupe(summary);
  const b = normalizeForDedupe(takeaway);
  if (!a || !b) return false;
  if (a === b) return true;
  if (b.length >= 12 && a.includes(b)) return true;
  if (a.length >= 12 && b.includes(a)) return true;
  return lineJaccardSimilarity(summary, takeaway) > 0.72;
}

function fieldNoteTakeawayDistinct(summary: string, nextThread: string, takeaway: string): boolean {
  if (takeawayRepeatsSummary(summary, takeaway)) return false;
  const nt = nextThread.trim();
  if (nt && lineJaccardSimilarity(takeaway, nt) > 0.55) return false;
  return true;
}

function filterEvidence(cf: ChapterCarryForward): ChapterCarryForward["evidence"] {
  const out: ChapterCarryForward["evidence"] = [];
  for (const g of cf.evidence ?? []) {
    const label = fixCarryForwardIdentifiers(g.label?.trim() ?? "");
    if (evidenceLabelMalformed(label)) continue;
    const items = (g.items ?? [])
      .map((x) => fixCarryForwardIdentifiers(x.trim()))
      .filter(
        (x) =>
          x &&
          !COMMIT_PREFIX.test(x) &&
          !hasSuspiciousTruncation(x) &&
          !hasCorporateFiller(x) &&
          !evidenceItemBad(x),
      );
    if (label && items.length > 0) {
      out.push({ label, items });
    }
  }
  return out;
}

export type CarryForwardView = {
  show: boolean;
  summary: string | null;
  talkingPoints: string[];
  evidence: ChapterCarryForward["evidence"];
  takeaway: string | null;
  nextThread: string | null;
};

export function resolveCarryForwardView(
  entry: KathaEntry,
  mode: PostStoryWritingMode,
): CarryForwardView | null {
  const raw = entry.chapter.carryForward;
  if (!raw) return null;

  let summary = fixCarryForwardIdentifiers(raw.summary?.trim() ?? "");
  summary = trimSummaryCaveats(summary);
  if (!summary || hasSuspiciousTruncation(summary) || hasCorporateFiller(summary)) {
    return null;
  }

  const maxTalking =
    mode === "field_note" ? 2 : mode === "monthly_arc" || mode === "year_to_date" ? 4 : 3;

  const talkingPoints = (raw.talkingPoints ?? [])
    .map((t) => fixCarryForwardIdentifiers(t.trim()))
    .filter((t) => t.length >= 8 && !hasSuspiciousTruncation(t) && !hasCorporateFiller(t))
    .slice(0, maxTalking);

  const evidence = filterEvidence(raw);

  const nextThread = (() => {
    const n = fixCarryForwardIdentifiers((raw.nextThread ?? "").trim());
    if (!n || hasSuspiciousTruncation(n) || hasCorporateFiller(n)) return "";
    const low = n.toLowerCase();
    if (low.includes("continue improving") || low.includes("keep improving the system")) return "";
    if (VAGUE_NEXT_THREAD.test(n)) return "";
    return n;
  })();

  let takeaway = fixCarryForwardIdentifiers((raw.takeaway ?? "").trim());
  if (!takeaway || hasSuspiciousTruncation(takeaway) || hasCorporateFiller(takeaway)) {
    takeaway = "";
  } else if (takeawayRepeatsSummary(summary, takeaway)) {
    takeaway = "";
  } else if (mode === "field_note" && !fieldNoteTakeawayDistinct(summary, nextThread, takeaway)) {
    takeaway = "";
  }

  const show = Boolean(summary);
  if (!show) return null;

  return {
    show: true,
    summary: summary || null,
    talkingPoints,
    evidence,
    takeaway: takeaway || null,
    nextThread: nextThread || null,
  };
}
