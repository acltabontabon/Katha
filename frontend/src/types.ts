export type RangePreset = "weekly" | "monthly" | "ytd" | "custom";

/** Lightweight row from SQLite for recent chapter lists */
export interface ChapterSummary {
  id: string;
  title: string;
  rangeType: string;
  rangeStart: string;
  rangeEnd: string;
  createdAt: string;
}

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
  whatHappened?: string;
  whyItMattered?: string;
  evidenceCommits?: string[];
  activityCount: number;
  themes: string[];
}

/** Repositories beyond topProjects (max five) for multi-repo chapters. */
export interface OtherRepositoriesSummary {
  count: number;
  repositories?: string[];
  summary?: string;
}

export interface Stage3ValidationDebug {
  allowedRepositories?: string[];
  topProjectsReturned?: string[];
  invalidTopProjects?: string[];
  syntheticRollupsDetected?: string[];
  movedSyntheticRollupsToSummary?: boolean;
  topProjectsCount?: number;
  otherRepositoriesSummaryCount?: number;
  optionalWarnings?: string[];
  fatalErrors?: string[];
}

export interface GenerationInfo {
  provider: "ollama" | "template" | string;
  modelName: string;
  tone?: string;
  diagnostics?: GenerationDiagnostics;
}

export interface GenerationProgress {
  stage: string;
  label: string;
  progress: number;
  detail?: string;
  current?: number;
  total?: number;
}

export interface NormalizationDiagnostics {
  removedDuplicateParagraphs: number;
  removedNearDuplicateParagraphs: number;
  removedDuplicateListItems: number;
  fieldsChanged?: string[];
  removedContentPreviews?: string[];
}

export interface StoryCanonicalDiagnostics {
  rawStoryFieldPresent: boolean;
  rawSummaryFieldPresent: boolean;
  rawStoryHookPresent: boolean;
  rawStoryReflectionPresent: boolean;
  rawStoryMeaningPresent: boolean;
  canonicalParagraphCountBeforeDedupe: number;
  canonicalParagraphCountAfterDedupe: number;
  duplicateParagraphsRemoved: number;
  duplicateSourceFieldsRemoved: number;
  storyType: string;
  smallActivityModeApplied: boolean;
}

export interface GenerationStageDiagnostics {
  stage: string;
  startedAt: string;
  durationMs: number;
  promptChars: number;
  responseStatus: number;
  errorType: string;
  rawError: string;
  parseError: string;
  retried: boolean;
  retryCount: number;
  finalResult: string;
  timeoutMs?: number;
  repoCount?: number;
  evidenceCount?: number;
  promptCharsBeforeCompact?: number;
  promptCharsAfterCompact?: number;
  schemaRecovery?: string;
  rawModelOutputPreview?: string;
  extractedJsonPreview?: string;
  detectedThinkingBlock?: string;
  detectedMarkdownFence?: string;
  detectedJsonCandidate?: string;
  normalization?: NormalizationDiagnostics;
  storyIncompleteContract?: Stage3StoryIncompleteDiagnostics;
  fatalErrors?: string[];
  repairableIssues?: string[];
  warnings?: string[];
  optionalBackfillApplied?: boolean;
  hiddenOptionalSections?: string[];
  finalRenderedSections?: string[];
  missingOptionalSections?: string[];
  coreStoryValid?: boolean;
  generationSucceededWithWarnings?: boolean;
  stage3ValidationDebug?: Stage3ValidationDebug;
}

export interface Stage3StoryIncompleteDiagnostics {
  rawModelJsonKeys?: string[];
  normalizedTitlePresent?: boolean;
  normalizedStoryType?: string;
  storyParagraphsBeforeTrimCount: number;
  storyParagraphsAfterTrimCount: number;
  legacyFieldsFound?: string[];
  fallbackMappingUsed?: string;
  storyParagraphFallbackUsed: boolean;
  failureReason?: string;
}

export interface GenerationDiagnostics {
  provider: string;
  modelName: string;
  endpoint: string;
  startedAt: string;
  durationMs: number;
  activityCount: number;
  repoCount: number;
  selectedCommits: number;
  promptChars: number;
  responseStatus: number;
  errorType: string;
  rawError: string;
  parseError: string;
  retried: boolean;
  retryCount: number;
  finalResult: string;
  failedStage: string;
  stages: GenerationStageDiagnostics[];
  debugSummary?: string;
  validationResult: string;
  validationReasons?: string[];
  unloadAttempted: boolean;
  unloadResult: string;
  unloadError?: string;
  narrativeTrace?: unknown;
  storyCanonical?: StoryCanonicalDiagnostics;
  fatalErrors?: string[];
  repairableIssues?: string[];
  warnings?: string[];
  optionalBackfillApplied?: boolean;
  hiddenOptionalSections?: string[];
  finalRenderedSections?: string[];
  missingOptionalSections?: string[];
  coreStoryValid?: boolean;
  generationSucceededWithWarnings?: boolean;
}

export interface TimeRange {
  preset: RangePreset;
  from: string;
  to: string;
}

export type SourceProviderID = "github" | "gitlab";

export interface SourceMetadata {
  provider: SourceProviderID | string;
  host: string;
  scope?: string;
}

/** Mirrors backend SourceProviderStateDTO / wails models. */
export interface SourceProviderState {
  active: string;
  configured: string[];
  githubConnected: boolean;
  gitlabConnected: boolean;
  gitlabHost?: string;
  gitlabScope?: string;
  gitlabGroupPath?: string;
  gitlabProjectPaths?: string[];
  gitlabSkipMergeRequests: boolean;
  gitlabSkipIssues: boolean;
  gitlabIncludeArchived: boolean;
  /** Multiline commit email aliases (local only); from GetSourceProviderState when connected. */
  gitlabCommitEmailAliases?: string;
}

export interface KathaEntry {
  id: string;
  createdAt: string;
  range: TimeRange;
  title: string;
  storyParagraphs?: string[];
  storyType?: string;
  summary: string;
  narrativeSummary?: string;
  storyHook?: string;
  storyExecution?: string;
  storyReflection?: string;
  storyMeaning?: string;
  opening?: string;
  openingEvidence?: string[];
  workstreams: string[];
  topProjects: TopProject[];
  otherRepositoriesSummary?: OtherRepositoriesSummary;
  keyMoments: string[];
  keyMomentsEvidence?: string[][];
  problemsSolved: string[];
  problemsSolvedEvidence?: string[][];
  frictionPoints: string[];
  frictionEvidence?: string[][];
  learnings: string[];
  learningsEvidence?: string[][];
  evidence: EvidenceItem[];
  performanceReviewNotes: string[];
  performanceEvidence?: string[][];
  nextChapter: string[];
  themes: string[];
  narrative: string;
  raw: string[];
  timeline: TimelineItem[];
  generation: GenerationInfo;
  activitySummary?: ActivitySummary;
  sourceMetadata?: SourceMetadata;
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
  gitlabConnected?: boolean;
  selectedDefaultRange: string;
  githubUsername: string;
  githubAvatarUrl: string;
  gitlabUsername?: string;
  gitlabAvatarUrl?: string;
  sampleActivityCount: number;
  accessibleReposCount: number;
  downloadCompleted?: number;
  downloadTotal?: number;
  downloadLastStatus?: string;
}

/** Mirrors backend LocalAIDiagnosticsDTO / CheckLocalWriter payload. */
export interface LocalAIDiagnostics {
  apiReachable: boolean;
  apiServerStatus: string;
  apiEndpoint: string;
  apiError: string;
  desktopAppFound: boolean;
  desktopAppPath: string;
  cliFound: boolean;
  cliPath: string;
  cliStatus: string;
  runningProcesses: { pid: number; command: string }[];
  expectedModel: string;
  installedModels: string[];
  modelAvailable: boolean;
  modelStatus: string;
  readiness: string;
  canGenerate: boolean;
  canInstall: boolean;
  canStart: boolean;
  canPullModel: boolean;
  lastCheckAt: string;
  platform: string;
  appDataPath: string;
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

export interface GitLabVerificationResult {
  connected: boolean;
  host: string;
  username: string;
  avatarUrl: string;
  sampleActivityCount: number;
  accessibleProjectsCount: number;
  errorMessage: string;
  details: string;
}
