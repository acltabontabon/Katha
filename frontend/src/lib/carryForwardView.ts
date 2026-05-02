import type { KathaEntry } from "../types";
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

/** Mirrors Go carryForwardCorporateFillerRE + HR-style bans (client-side hide). */
const CORPORATE_FILLER =
  /\b(improved|enhanced|enabled|streamlined|robust|scalable|impact|stakeholders)\b|\bbetter\s+user\s+experience\b|\buser\s+experience\s+improvements?\b|\bstreamlined\s+workflows?\b|\brobust\s+and\s+scalable\b|\bstakeholder\s+impact\b|\bstakeholder\s+value\b|\benhanced\s+productivity\b|\bsignificant\s+improvements?\b|\boverall\s+usability\b|\breusable\s+summary\b|\bcontinuous\s+improvement\b|\bproductivity\s+improvements?\b/i;

const HR_FILLER =
  /manager\s+summary|performance\s+review|status-ready|status\s+ready|achievement\s+summary|proof\s+points?/i;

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

function sentenceCountSummary(s: string): number {
  return s
    .trim()
    .split(/[.!?]+/)
    .map((p) => p.trim())
    .filter((p) => p !== "").length;
}

function summaryHasCaveat(s: string): boolean {
  const low = s.toLowerCase();
  return SUMMARY_CAVEAT_SUBSTRINGS.some((sub) => low.includes(sub));
}

/** Mirrors Go scrub for cached entries (takeaway / short prose). */
export function trimSummaryCaveats(s: string): string {
  const t = s.trim();
  if (!t) return "";
  const needs = sentenceCountSummary(t) > 2 || summaryHasCaveat(t);
  if (!needs) return t;
  const parts = t
    .trim()
    .split(/[.!?]+/)
    .map((p) => p.trim())
    .filter((p) => p !== "");
  if (parts.length === 0) return t;
  const kept = parts.filter((p) => !summaryHasCaveat(p));
  const chosen = kept.length > 0 ? kept.slice(0, 2) : [parts[0] ?? ""];
  let out = chosen.join(". ").trim();
  if (out && !/[.!?]$/.test(out)) out += ".";
  return out;
}

function hasSuspiciousTruncation(text: string): boolean {
  return /\b(?:bootstr|reposit|implem|transp)\b/i.test(text);
}

function hasCorporateFiller(text: string): boolean {
  return CORPORATE_FILLER.test(text);
}

function hasHrFiller(text: string): boolean {
  return HR_FILLER.test(text);
}

function chapterPlainText(entry: KathaEntry): string {
  return [entry.chapter.title, entry.chapter.openingLine, ...entry.chapter.body].join(" ").trim();
}

function proseOk(s: string, chapterBits: string): boolean {
  const t = s.trim();
  if (!t || hasSuspiciousTruncation(t) || hasCorporateFiller(t) || hasHrFiller(t)) return false;
  if (lineJaccardSimilarity(chapterBits, t) > 0.52) return false;
  return true;
}

export type PostMemoryView =
  | { kind: "field_note"; takeaway: string; keepGoingWith: string[] }
  | { kind: "chapter"; whatMovedForward: string; whyItMattered: string; whatToContinue?: string }
  | { kind: "arc"; oneSentence: string; lines: string[]; whatThisSays?: string; whatToContinue?: string };

/** Resolves carryForward v2 for post-chapter UI; returns null for legacy or filler. */
export function resolvePostMemoryView(entry: KathaEntry, mode: PostStoryWritingMode): PostMemoryView | null {
  const raw = entry.chapter.carryForward;
  if (!raw || raw.version !== 2) return null;
  const chapterBits = chapterPlainText(entry);

  if (mode === "field_note") {
    let takeaway = fixCarryForwardIdentifiers((raw.takeaway ?? "").trim());
    takeaway = trimSummaryCaveats(takeaway);
    if (!takeaway || !proseOk(takeaway, chapterBits)) return null;
    const sc = sentenceCountSummary(takeaway);
    if (sc < 1 || sc > 2) return null;
    const kg = (raw.keepGoingWith ?? [])
      .map((x) => fixCarryForwardIdentifiers(x.trim()))
      .filter(
        (x) =>
          x.length >= 4 &&
          !COMMIT_PREFIX.test(x) &&
          !hasSuspiciousTruncation(x) &&
          !hasCorporateFiller(x) &&
          !hasHrFiller(x),
      )
      .slice(0, 4);
    if (kg.length < 2) return null;
    return { kind: "field_note", takeaway, keepGoingWith: kg };
  }

  if (mode === "monthly_arc" || mode === "year_to_date") {
    const oneSentence = fixCarryForwardIdentifiers((raw.oneSentence ?? "").trim());
    if (!oneSentence || sentenceCountSummary(oneSentence) !== 1 || !proseOk(oneSentence, chapterBits)) return null;
    const lines = (raw.whatMovedForwardLines ?? [])
      .map((x) => fixCarryForwardIdentifiers(x.trim()))
      .filter(
        (x) =>
          x.length >= 6 &&
          !COMMIT_PREFIX.test(x) &&
          !hasSuspiciousTruncation(x) &&
          !hasCorporateFiller(x) &&
          !hasHrFiller(x),
      )
      .slice(0, 5);
    const minLines = mode === "year_to_date" ? 2 : 3;
    if (lines.length < minLines) return null;

    let whatThisSaysOut: string | undefined;
    const rawWts = fixCarryForwardIdentifiers((raw.whatThisSays ?? "").trim());
    const wtsTrimmed = trimSummaryCaveats(rawWts);
    if (wtsTrimmed) {
      const wtsSc = sentenceCountSummary(wtsTrimmed);
      const wtsOk = wtsSc >= 1 && wtsSc <= 3 && proseOk(wtsTrimmed, chapterBits);
      if (mode === "monthly_arc") {
        if (!wtsOk) return null;
        whatThisSaysOut = wtsTrimmed;
      } else {
        // year_to_date: optional interpretive line — omit when empty or weak (matches server polish).
        if (wtsOk) whatThisSaysOut = wtsTrimmed;
      }
    } else if (mode === "monthly_arc") {
      return null;
    }

    let whatToContinue = fixCarryForwardIdentifiers((raw.whatToContinue ?? "").trim());
    whatToContinue = trimSummaryCaveats(whatToContinue);
    const wtcSc = sentenceCountSummary(whatToContinue);
    const arc: { kind: "arc"; oneSentence: string; lines: string[]; whatThisSays?: string; whatToContinue?: string } = {
      kind: "arc",
      oneSentence,
      lines,
      whatThisSays: whatThisSaysOut,
    };
    if (whatToContinue && wtcSc >= 1 && wtcSc <= 2 && proseOk(whatToContinue, chapterBits)) {
      arc.whatToContinue = whatToContinue;
    }
    return arc;
  }

  let whatMovedForward = fixCarryForwardIdentifiers((raw.whatMovedForward ?? "").trim());
  whatMovedForward = trimSummaryCaveats(whatMovedForward);
  const wmfSc = sentenceCountSummary(whatMovedForward);
  if (!whatMovedForward || wmfSc < 1 || wmfSc > 3 || !proseOk(whatMovedForward, chapterBits)) return null;

  let whyItMattered = fixCarryForwardIdentifiers((raw.whyItMattered ?? "").trim());
  whyItMattered = trimSummaryCaveats(whyItMattered);
  const wimSc = sentenceCountSummary(whyItMattered);
  if (!whyItMattered || wimSc < 1 || wimSc > 2 || !proseOk(whyItMattered, chapterBits)) return null;

  let whatToContinue = fixCarryForwardIdentifiers((raw.whatToContinue ?? "").trim());
  whatToContinue = trimSummaryCaveats(whatToContinue);
  const wtcSc = sentenceCountSummary(whatToContinue);
  const chapter: { kind: "chapter"; whatMovedForward: string; whyItMattered: string; whatToContinue?: string } = {
    kind: "chapter",
    whatMovedForward,
    whyItMattered,
  };
  if (whatToContinue && wtcSc >= 1 && wtcSc <= 2 && proseOk(whatToContinue, chapterBits)) {
    chapter.whatToContinue = whatToContinue;
  }
  return chapter;
}
