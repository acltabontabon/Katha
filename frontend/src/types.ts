export type RangePreset = "weekly" | "monthly" | "ytd" | "custom";
export type MockTheme =
  | "balanced"
  | "feature-heavy"
  | "bug-fixing"
  | "refactor-cleanup"
  | "chaotic-incident";

export interface TimelineItem {
  label: string;
  at: string;
  kind: string;
}

export interface TimeRange {
  preset: RangePreset;
  from: string;
  to: string;
}

export interface KathaEntry {
  id: string;
  createdAt: string;
  range: TimeRange;
  title: string;
  summary: string;
  workstreams: string[];
  keyMoments: string[];
  problemsSolved: string[];
  frictionPoints: string[];
  learnings: string[];
  evidence: string[];
  performanceReviewNotes: string[];
  nextChapter: string;
  narrative: string;
  raw: string[];
  timeline: TimelineItem[];
}
