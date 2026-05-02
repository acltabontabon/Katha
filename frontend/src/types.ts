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
  rawModelOutputPreview?: string;
  extractedJsonPreview?: string;
  detectedThinkingBlock?: string;
  detectedMarkdownFence?: string;
  detectedJsonCandidate?: string;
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
  validationResult: string;
  validationReasons?: string[];
  unloadAttempted: boolean;
  unloadResult: string;
  unloadError?: string;
  phraseHopsUsed?: number;
  fieldRepairsApplied?: number;
  compressedThemeCount?: number;
  finalPromptMaterialCount?: number;
  repairAttempted?: boolean;
  repairSucceeded?: boolean;
  /** Primary chapter Ollama round-trip (mirrors backend diagnostics.stage1). */
  stage1?: GenerationStageDiagnostics;
  /** Structural JSON repair round-trip when extraction or chapter decode fails. */
  jsonRepair?: GenerationStageDiagnostics;
  contentRepairAttempted?: boolean;
  contentRepairFields?: string[];
  validationReasonsBeforeRepair?: string[];
  validationReasonsAfterRepair?: string[];
  optionalFieldsDropped?: string[];
  deterministicFieldsAdjusted?: string[];
  validationWarnings?: string[];
  contentRepairSucceeded?: string;
}

/** Range as returned by the backend chapter JSON. */
export interface ChapterRange {
  preset?: RangePreset;
  /** ISO timestamps (alias for backend `start`/`end` after mapping). */
  from: string;
  to: string;
  /** Human label from the server (e.g. "Past week"). */
  label?: string;
}

export type SourceProviderID = "github" | "gitlab";

export interface SourceMetadata {
  provider: SourceProviderID | string;
  host: string;
  scope?: string;
}

export interface ChapterSource {
  provider: "github" | "gitlab" | "mixed" | string;
  mainSources: number;
  smallerTouches: number;
  scannedSources: number;
}

export interface ChapterEvidenceGroup {
  label: string;
  items: string[];
}

/** Post-chapter work memory (v2) or legacy v1 fields when `version` is not 2. */
export interface ChapterCarryForward {
  version?: number;
  summary?: string;
  talkingPoints?: string[];
  evidence?: ChapterEvidenceGroup[];
  takeaway?: string;
  nextThread?: string;
  keepGoingWith?: string[];
  whatMovedForward?: string;
  whyItMattered?: string;
  whatToContinue?: string;
  oneSentence?: string;
  whatMovedForwardLines?: string[];
  whatThisSays?: string;
}

export interface ChapterNarrative {
  number: number;
  title: string;
  openingLine: string;
  body: string[];
  closingLine: string | null;
  tags: string[];
  carryForward?: ChapterCarryForward;
}

export interface MaterialFragment {
  source: string;
  label: string;
  details: string[];
}

export interface MaterialThread {
  label: string;
  summary: string;
}

export interface ChapterMaterial {
  fragments: MaterialFragment[];
  thread: MaterialThread;
}

/** One saved Katha chapter (matches backend KathaDTO). */
export interface KathaEntry {
  id: string;
  createdAt: string;
  range: ChapterRange;
  source: ChapterSource;
  chapter: ChapterNarrative;
  material: ChapterMaterial;
  generation: GenerationInfo;
  sourceMetadata?: SourceMetadata;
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
  gitlabCommitEmailAliases?: string;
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
