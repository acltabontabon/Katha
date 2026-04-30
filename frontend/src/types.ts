export type RangePreset = "weekly" | "monthly" | "ytd" | "custom";

export interface ActivitySummary {
  commitCount: number;
  pullRequestCount: number;
  issueCount: number;
  repositoryCount: number;
  skippedRepoCount: number;
  skippedRepoDetails: string[];
  hasPartialFailures: boolean;
  userMessage: string;
  details: string;
}

export interface TimelineItem {
  label: string;
  at: string;
  kind: string;
}

export interface EvidenceItem {
  label: string;
  repo: string;
  type: "commit" | "pull_request" | "issue" | string;
  url: string;
}

export interface TopProject {
  repo: string;
  summary: string;
  activityCount: number;
  themes: string[];
}

export interface GenerationInfo {
  provider: "ollama" | "template" | string;
  modelName: string;
  fallbackUsed: boolean;
  fallbackReason: string;
  note: string;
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
  opening?: string;
  workstreams: string[];
  topProjects: TopProject[];
  keyMoments: string[];
  problemsSolved: string[];
  frictionPoints: string[];
  learnings: string[];
  evidence: EvidenceItem[];
  performanceReviewNotes: string[];
  nextChapter: string;
  themes: string[];
  narrative: string;
  raw: string[];
  timeline: TimelineItem[];
  generation: GenerationInfo;
  activitySummary?: ActivitySummary;
}

export interface SetupStatus {
  installed: boolean;
  running: boolean;
  modelAvailable: boolean;
  testPassed: boolean;
  testPreview: string;
  currentStep: string;
  errorMessage: string;
  actionableMessage: string;
  details: string;
  errorCode: string;
  progressMessage: string;
  suggestedActions: string[];
  canOpenOllama: boolean;
  setupCompleted: boolean;
  modelName: string;
  needsOnboarding: boolean;
  isAutoStart: boolean;
  localAIReady: boolean;
  githubConnected: boolean;
  selectedDefaultRange: string;
  githubUsername: string;
  githubAvatarUrl: string;
  sampleActivityCount: number;
  accessibleReposCount: number;
}

export interface GitHubVerificationResult {
  connected: boolean;
  username: string;
  avatarUrl: string;
  sampleActivityCount: number;
  accessibleReposCount: number;
  errorMessage: string;
  details: string;
}
