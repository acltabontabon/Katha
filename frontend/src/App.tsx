import { motion } from "framer-motion";
import { AnimatePresence } from "./components/ui/AnimatePresence";
import {
  Component,
  type ReactNode,
  useCallback,
  useEffect,
  useRef,
  useState,
} from "react";
import {
  CheckLocalWriter,
  GetAppVersion,
  GetChapter,
  GetSetupStatus,
  GetStartupContext,
  OpenGitHubTokenSettings,
  RecentChapters,
  RemoveGitHubToken,
  RemoveGitLabToken,
  RunModelTest,
  RunSetup,
  SetSelectedDefaultRange,
  VerifyGitHubToken,
  VerifyGitLabToken,
  WriteKatha,
} from "../wailsjs/go/main/App";
import { EventsOff, EventsOn } from "../wailsjs/runtime/runtime";
import { AppShell } from "./components/AppShell";
import { ChapterHero } from "./components/ChapterHero";
import { ChapterPageTransition } from "./components/ChapterPageTransition";
import { ChapterJournalActions } from "./components/ChapterJournalActions";
import { ContinueStorySection } from "./components/ContinueStorySection";
import { EmptyStoryState } from "./components/EmptyStoryState";
import { KathaHeader } from "./components/KathaHeader";
import { KathaTimelineDrawer } from "./components/KathaTimelineDrawer";
import {
  GenerationLoadingCard,
  INITIAL_GENERATION_PROGRESS,
} from "./components/GenerationLoadingCard";
import { PastChapters } from "./components/PastChapters";
import { PastChaptersDrawer } from "./components/PastChaptersDrawer";
import { StorySections } from "./components/StorySections";
import { SetupScreen } from "./components/setup/SetupScreen";
import { WriteNextChapterSticky } from "./components/WriteNextChapterSticky";
import { buildKathaMarkdown } from "./lib/buildKathaMarkdown";
import {
  pageTurnSignBetweenChapters,
  type PageTurnDirection,
} from "./lib/chapterPageTurn";
import {
  diagnosticsFromCheckPayload,
  isCacheFresh,
  parseLocalWriterStatus,
  type LocalWriterStatus,
  readReadyCache,
  writeReadyCache,
} from "./lib/localWriterStatus";
import { sceneTransition } from "./lib/motionPresets";
import type {
  LocalAIDiagnostics,
  ChapterSummary,
  GenerationDiagnostics,
  GenerationProgress,
  GenerationStageDiagnostics,
  GitHubVerificationResult,
  GitLabVerificationResult,
  KathaEntry,
  RangePreset,
  SetupStatus,
} from "./types";

const KATHA_GENERATION_PROGRESS = "katha:generation-progress";

const DEFAULT_EMPTY_ACTIVITY_HINT =
  "Try a wider range, check token repository access, and confirm selected repositories have recent commits, pull requests, or issues.";

const DEFAULT_SETUP_MODEL = "qwen3:8b";
const GENERATION_ERROR_PREFIX = "OLLAMA_GENERATION_FAILED:";

function normalizeNextChapter(raw: unknown): string[] {
  if (Array.isArray(raw)) {
    return raw.filter((x): x is string => typeof x === "string" && x.trim().length > 0);
  }
  if (typeof raw === "string" && raw.trim()) {
    return [raw.trim()];
  }
  return [];
}

function normalizeStringArray(raw: unknown): string[] {
  if (!Array.isArray(raw)) return [];
  return raw.filter((x): x is string => typeof x === "string" && x.trim().length > 0);
}

function parseOtherRepositoriesSummary(
  raw: unknown,
): KathaEntry["otherRepositoriesSummary"] {
  if (!raw || typeof raw !== "object") return undefined;
  const o = raw as Record<string, unknown>;
  const count = typeof o.count === "number" && o.count > 0 ? o.count : 0;
  if (count <= 0) return undefined;
  const repos = Array.isArray(o.repositories)
    ? o.repositories.filter((x): x is string => typeof x === "string" && x.trim().length > 0)
    : [];
  const summary = typeof o.summary === "string" ? o.summary.trim() : "";
  return {
    count,
    repositories: repos.length ? repos : undefined,
    summary: summary || undefined,
  };
}

function toEntry(input: unknown): KathaEntry {
  const source = (input ?? {}) as Record<string, unknown>;
  const generationSource = (source.generation ?? {}) as Record<string, unknown>;
  const topProjects = Array.isArray(source.topProjects) ? source.topProjects : [];
  const evidence = Array.isArray(source.evidence) ? source.evidence : [];
  const timeline = Array.isArray(source.timeline) ? source.timeline : [];
  return {
    ...(source as unknown as KathaEntry),
    storyParagraphs: normalizeStringArray(source.storyParagraphs),
    storyType: typeof source.storyType === "string" ? source.storyType : undefined,
    workstreams: normalizeStringArray(source.workstreams),
    topProjects: (topProjects as KathaEntry["topProjects"]).map((project) => ({
      ...project,
      activityCount:
        Number.isFinite(project.activityCount) && project.activityCount > 0
          ? project.activityCount
          : 0,
    })),
    otherRepositoriesSummary: parseOtherRepositoriesSummary(source.otherRepositoriesSummary),
    themes: normalizeStringArray(source.themes),
    keyMoments: normalizeStringArray(source.keyMoments),
    problemsSolved: normalizeStringArray(source.problemsSolved),
    frictionPoints: normalizeStringArray(source.frictionPoints),
    learnings: (() => {
      const base = normalizeStringArray(source.learnings);
      const wch = normalizeStringArray(
        (source as Record<string, unknown>).whatChangedHowYouThink,
      );
      if (wch.length === 0) return base;
      if (base.length === 0) return wch;
      return [...base, ...wch];
    })(),
    performanceReviewNotes: normalizeStringArray(source.performanceReviewNotes),
    evidence: evidence as KathaEntry["evidence"],
    timeline: timeline as KathaEntry["timeline"],
    opening: typeof source.opening === "string" ? source.opening : undefined,
    narrativeSummary:
      typeof source.narrativeSummary === "string" ? source.narrativeSummary : undefined,
    storyHook: typeof source.storyHook === "string" ? source.storyHook : undefined,
    storyExecution:
      typeof source.storyExecution === "string" ? source.storyExecution : undefined,
    storyReflection:
      typeof source.storyReflection === "string" ? source.storyReflection : undefined,
    storyMeaning: typeof source.storyMeaning === "string" ? source.storyMeaning : undefined,
    nextChapter: normalizeNextChapter(source.nextChapter),
    generation: {
      provider:
        typeof generationSource.provider === "string"
          ? generationSource.provider
          : "ollama",
      modelName:
        typeof generationSource.modelName === "string"
          ? generationSource.modelName
          : "",
      tone: typeof generationSource.tone === "string" ? generationSource.tone : undefined,
      diagnostics:
        generationSource.diagnostics && typeof generationSource.diagnostics === "object"
          ? (generationSource.diagnostics as KathaEntry["generation"]["diagnostics"])
          : undefined,
    },
  };
}

type GenerationFailureState = {
  title: string;
  message: string;
  reason: string;
  code: string;
  suggestedAction?: string;
  details: GenerationDiagnostics | null;
};

function parseGenerationFailure(raw: string): GenerationFailureState | null {
  const markerIndex = raw.indexOf(GENERATION_ERROR_PREFIX);
  if (markerIndex === -1) return null;
  const payload = raw.slice(markerIndex + GENERATION_ERROR_PREFIX.length);
  try {
    const parsed = JSON.parse(payload) as {
      title?: string;
      message?: string;
      reason?: string;
      code?: string;
      suggestedAction?: string;
      details?: GenerationDiagnostics;
    };
    const suggestedAction =
      typeof parsed.suggestedAction === "string" && parsed.suggestedAction.trim().length > 0
        ? parsed.suggestedAction.trim()
        : undefined;
    return {
      title: parsed.title || "Local AI could not finish this Katha.",
      message:
        parsed.message ||
        "Katha found your activity, but the local model could not produce a valid journal entry.",
      reason: parsed.reason || "Ollama could not complete this generation.",
      code: parsed.code || "unknown",
      suggestedAction,
      details: parsed.details ?? null,
    };
  } catch {
    return null;
  }
}

function friendlyFailureAction(code: string): string {
  switch (code) {
    case "not_running":
      return "Open Local AI setup.";
    case "not_installed":
    case "endpoint_unreachable":
      return "Open Local AI setup.";
    case "model_missing":
      return "Open Local AI setup.";
    case "timeout":
      return "Try again or use a smaller date range.";
    case "prompt_too_large":
      return "Try a smaller date range.";
    case "json_parse_failed":
      return "Try again.";
    case "story_incomplete":
      return "Try again — Katha received valid JSON but could not find a usable story paragraph.";
    case "empty_response":
      return "Try again.";
    case "quality_check_failed":
      return "Try again (Katha compacts the Stage 3 prompt) or use a smaller range.";
    default:
      return "Try again.";
  }
}

function isGenerationReadyStatus(status: LocalWriterStatus): boolean {
  return status === "ready" || status === "server_running_cli_missing";
}

function stage3PromptCharsFromDetails(
  d: GenerationDiagnostics | undefined,
): number | null {
  if (!d?.stages?.length) return null;
  const s = d.stages.find(
    (x) => x.stage === "stage3:story" || x.stage.startsWith("stage3:"),
  );
  return typeof s?.promptChars === "number" ? s.promptChars : null;
}

function findJsonParseStageDiagnostics(
  det: GenerationDiagnostics,
): GenerationStageDiagnostics | null {
  const fs = det.failedStage?.trim();
  if (fs && det.stages?.length) {
    const match = det.stages.find(
      (s) => s.stage === fs || s.stage.startsWith(`${fs}:`),
    );
    if (
      match &&
      (match.errorType === "json_parse_failed" ||
        (match.rawModelOutputPreview && match.rawModelOutputPreview.length > 0) ||
        (match.extractedJsonPreview && match.extractedJsonPreview.length > 0))
    ) {
      return match;
    }
  }
  for (let i = (det.stages?.length ?? 0) - 1; i >= 0; i--) {
    const s = det.stages[i];
    if (s.errorType === "json_parse_failed" || s.parseError) return s;
  }
  return null;
}

type ChapterRenderBoundaryProps = {
  resetKey: string;
  onRetry: () => void;
  children: ReactNode;
};

type ChapterRenderBoundaryState = {
  hasError: boolean;
};

class ChapterRenderBoundary extends Component<
  ChapterRenderBoundaryProps,
  ChapterRenderBoundaryState
> {
  state: ChapterRenderBoundaryState = { hasError: false };

  static getDerivedStateFromError(): ChapterRenderBoundaryState {
    return { hasError: true };
  }

  componentDidUpdate(prevProps: ChapterRenderBoundaryProps): void {
    if (prevProps.resetKey !== this.props.resetKey && this.state.hasError) {
      this.setState({ hasError: false });
    }
  }

  render() {
    if (this.state.hasError) {
      return (
        <motion.div
          initial={{ opacity: 0, y: -6 }}
          animate={{ opacity: 1, y: 0 }}
          role="alert"
          className="mb-6 rounded-2xl border border-rose-200 bg-rose-50 px-4 py-4 text-sm text-rose-900"
        >
          <p className="font-semibold">This chapter could not be displayed.</p>
          <p className="mt-1">Try generating again. If it keeps happening, open Local AI setup.</p>
          <button
            type="button"
            onClick={this.props.onRetry}
            className="mt-3 rounded-xl bg-rose-700 px-3 py-1.5 text-xs font-semibold text-white"
          >
            Generate again
          </button>
        </motion.div>
      );
    }
    return this.props.children;
  }
}

function App() {
  const [preset, setPreset] = useState<RangePreset>("weekly");
  const [customFrom, setCustomFrom] = useState("");
  const [customTo, setCustomTo] = useState("");
  const [loading, setLoading] = useState(false);
  const [genProgress, setGenProgress] = useState<GenerationProgress | null>(null);
  const [genIndeterminate, setGenIndeterminate] = useState(false);
  const genEventsReceivedRef = useRef(false);
  const [rawOpen, setRawOpen] = useState(false);
  const [pastDrawerOpen, setPastDrawerOpen] = useState(false);
  const [active, setActive] = useState<KathaEntry | null>(null);
  const [chapterSummaries, setChapterSummaries] = useState<ChapterSummary[]>([]);
  const [persistWarning, setPersistWarning] = useState("");
  const [error, setError] = useState("");
  const [generationFailure, setGenerationFailure] =
    useState<GenerationFailureState | null>(null);
  const [emptyActivityMessage, setEmptyActivityMessage] = useState("");
  const [emptyActivityHint, setEmptyActivityHint] = useState("");
  const [focusMode, setFocusMode] = useState(false);
  const [revealStage, setRevealStage] = useState(4);
  const [revealToken, setRevealToken] = useState(0);
  const [chapterPageDirection, setChapterPageDirection] = useState<PageTurnDirection>(1);
  const [setupStatus, setSetupStatus] = useState<SetupStatus | null>(null);
  const [showSetupScreen, setShowSetupScreen] = useState(false);
  const [setupInProgress, setSetupInProgress] = useState(false);
  const [setupStepIndex, setSetupStepIndex] = useState(0);
  const [setupActiveMessage, setSetupActiveMessage] = useState("Looking for Ollama...");
  const [setupModelTesting, setSetupModelTesting] = useState(false);
  const [githubVerification, setGitHubVerification] =
    useState<GitHubVerificationResult | null>(null);
  const [githubVerifying, setGitHubVerifying] = useState(false);
  const [gitlabVerification, setGitLabVerification] =
    useState<GitLabVerificationResult | null>(null);
  const [gitlabVerifying, setGitLabVerifying] = useState(false);
  const [isXlViewport, setIsXlViewport] = useState(false);
  const [localWriterStatus, setLocalWriterStatus] =
    useState<LocalWriterStatus>("checking");
  const [localWriterMeta, setLocalWriterMeta] = useState<{
    modelName: string;
    endpoint: string;
    lastCheckedAt: string | null;
    errorMessage?: string;
  } | null>(null);
  const [localAIDiagnostics, setLocalAIDiagnostics] = useState<LocalAIDiagnostics | null>(null);
  const [setupProbeBusy, setSetupProbeBusy] = useState(false);
  const [showLocalWriterBlocker, setShowLocalWriterBlocker] = useState(false);
  const chapterTopRef = useRef<HTMLDivElement>(null);
  const activeRef = useRef<KathaEntry | null>(null);
  const chapterSummariesRef = useRef<ChapterSummary[]>([]);
  const continueSectionRef = useRef<HTMLElement | null>(null);
  const startupContextRef = useRef<{
    setupCompleted: boolean;
    githubConnected: boolean;
    gitlabConnected: boolean;
    modelName: string;
    endpoint: string;
    ollamaHost: string;
  } | null>(null);
  const probingRef = useRef(false);
  const [appSemVer, setAppSemVer] = useState("");

  activeRef.current = active;
  chapterSummariesRef.current = chapterSummaries;

  useEffect(() => {
    void GetAppVersion()
      .then((v: unknown) =>
        setAppSemVer(typeof v === "string" ? v.trim() : ""),
      )
      .catch(() => setAppSemVer(""));
  }, []);

  useEffect(() => {
    const mq = window.matchMedia("(min-width: 1280px)");
    const sync = () => setIsXlViewport(mq.matches);
    sync();
    mq.addEventListener("change", sync);
    return () => mq.removeEventListener("change", sync);
  }, []);

  useEffect(() => {
    if (!loading) {
      return;
    }
    const t = window.setTimeout(() => {
      if (!genEventsReceivedRef.current) {
        setGenIndeterminate(true);
      }
    }, 1000);
    return () => window.clearTimeout(t);
  }, [loading]);

  const reloadChapterSummaries = useCallback(async () => {
    const rows = await RecentChapters(50);
    const list = (rows as unknown[]).map((r) => {
      const x = (r ?? {}) as Record<string, unknown>;
      return {
        id: String(x.id ?? ""),
        title: String(x.title ?? ""),
        rangeType: String(x.rangeType ?? ""),
        rangeStart: String(x.rangeStart ?? ""),
        rangeEnd: String(x.rangeEnd ?? ""),
        createdAt: String(x.createdAt ?? ""),
      } satisfies ChapterSummary;
    });
    setChapterSummaries(list);
    return list;
  }, []);

  const loadChapterById = useCallback(async (id: string) => {
    const raw = await GetChapter(id);
    const entry = toEntry(raw);
    const prevId = activeRef.current?.id;
    if (prevId && prevId !== entry.id) {
      setChapterPageDirection(
        pageTurnSignBetweenChapters(prevId, entry.id, chapterSummariesRef.current),
      );
    }
    setActive(entry);
    return entry;
  }, []);

  const applyCheckLocalWriterResult = useCallback((probe: unknown) => {
    if (!probe || typeof probe !== "object") return;
    const p = probe as Record<string, unknown>;
    const next = parseLocalWriterStatus(p.status);
    setLocalWriterStatus(next);
    setLocalWriterMeta({
      modelName: String(p.modelName ?? ""),
      endpoint: String(p.endpoint ?? ""),
      lastCheckedAt: typeof p.checkedAt === "string" ? p.checkedAt : null,
      errorMessage:
        typeof p.errorMessage === "string" && p.errorMessage.trim() ? p.errorMessage : undefined,
    });
    setLocalAIDiagnostics(diagnosticsFromCheckPayload(p));
    if (next === "ready" && typeof p.checkedAt === "string") {
      writeReadyCache({
        ready: true,
        checkedAt: p.checkedAt,
        modelName: String(p.modelName ?? ""),
        endpoint: String(p.endpoint ?? ""),
      });
    }
  }, []);

  const recheckLocalWriterForSetup = useCallback(async () => {
    setSetupProbeBusy(true);
    setSetupStatus((prev) =>
      prev
        ? {
            ...prev,
            currentStep: "Checking Ollama",
            progressMessage: "Checking local writer…",
            downloadCompleted: 0,
            downloadTotal: 0,
            downloadLastStatus: "",
            errorMessage: "",
          }
        : prev,
    );
    try {
      const probe = await CheckLocalWriter();
      applyCheckLocalWriterResult(probe);
    } catch (e) {
      setLocalWriterStatus("error");
      setLocalAIDiagnostics(null);
      setLocalWriterMeta({
        modelName: startupContextRef.current?.modelName ?? "",
        endpoint: startupContextRef.current?.endpoint ?? "",
        lastCheckedAt: new Date().toISOString(),
        errorMessage: `${e}`,
      });
    } finally {
      setSetupProbeBusy(false);
    }
  }, [applyCheckLocalWriterResult]);

  const runReadinessProbe = useCallback(async () => {
    if (probingRef.current) return localWriterStatus;
    probingRef.current = true;
    try {
      const probe = await CheckLocalWriter();
      applyCheckLocalWriterResult(probe);
      return parseLocalWriterStatus((probe as { status?: unknown } | null)?.status);
    } catch (e) {
      setLocalWriterStatus("error");
      setLocalAIDiagnostics(null);
      setLocalWriterMeta({
        modelName: startupContextRef.current?.modelName ?? "",
        endpoint: startupContextRef.current?.endpoint ?? "",
        lastCheckedAt: new Date().toISOString(),
        errorMessage: `${e}`,
      });
      return "error" as LocalWriterStatus;
    } finally {
      probingRef.current = false;
    }
  }, [applyCheckLocalWriterResult, localWriterStatus]);

  useEffect(() => {
    if (!showSetupScreen) return;
    void recheckLocalWriterForSetup();
  }, [showSetupScreen, recheckLocalWriterForSetup]);

  useEffect(() => {
    let cancelled = false;
    const bootstrap = async () => {
      const historyPromise = reloadChapterSummaries().catch((e: unknown) => {
        if (!cancelled) setError(`${e}`);
        return [] as ChapterSummary[];
      });
      const ctxPromise = GetStartupContext().catch((e: unknown) => {
        if (!cancelled) setError(`${e}`);
        return null;
      });
      const [summaries, ctx] = await Promise.all([historyPromise, ctxPromise]);
      if (cancelled) return;

      if (!cancelled) {
        if (summaries.length === 0) {
          setActive(null);
        } else {
          try {
            await loadChapterById(summaries[0].id);
          } catch (e) {
            if (!cancelled) setError(`${e}`);
          }
        }
      }

      if (ctx) {
        const rawCtx = ctx as { ollamaHost?: string };
        const host = typeof rawCtx.ollamaHost === "string" ? rawCtx.ollamaHost : "";
        startupContextRef.current = {
          setupCompleted: ctx.setupCompleted,
          githubConnected: ctx.githubConnected,
          gitlabConnected: ctx.gitlabConnected,
          modelName: ctx.modelName ?? "",
          endpoint: ctx.ollamaEndpoint ?? "",
          ollamaHost: host,
        };
        if (ctx.selectedDefaultRange) {
          setPreset(ctx.selectedDefaultRange as RangePreset);
        }

        const isFirstTime =
          !ctx.setupCompleted &&
          !ctx.githubConnected &&
          !ctx.gitlabConnected &&
          (summaries?.length ?? 0) === 0;
        const noSourceConnected = !ctx.githubConnected && !ctx.gitlabConnected;
        setShowSetupScreen(isFirstTime || noSourceConnected);

        const cache = readReadyCache();
        const optimistic = isCacheFresh(
          cache,
          ctx.modelName ?? "",
          ctx.ollamaEndpoint ?? "",
        );
        if (optimistic) {
          setLocalWriterStatus("ready");
          setLocalWriterMeta({
            modelName: ctx.modelName ?? "",
            endpoint: ctx.ollamaEndpoint ?? "",
            lastCheckedAt: cache?.checkedAt ?? null,
          });
        } else {
          setLocalWriterStatus("checking");
        }
      }
    };
    void bootstrap();
    return () => {
      cancelled = true;
    };
  }, [reloadChapterSummaries, loadChapterById]);

  useEffect(() => {
    const handle = window.setTimeout(() => {
      void runReadinessProbe();
    }, 50);
    return () => window.clearTimeout(handle);
  }, [runReadinessProbe]);

  useEffect(() => {
    if (!active) return;
    if (revealStage !== 1) return;
    const t1 = window.setTimeout(
      () => setRevealStage((prev) => Math.max(prev, 2)),
      240,
    );
    const t2 = window.setTimeout(
      () => setRevealStage((prev) => Math.max(prev, 3)),
      520,
    );
    const t3 = window.setTimeout(
      () => setRevealStage((prev) => Math.max(prev, 4)),
      840,
    );
    return () => {
      window.clearTimeout(t1);
      window.clearTimeout(t2);
      window.clearTimeout(t3);
    };
  }, [active?.id, revealToken]);

  useEffect(() => {
    if (!focusMode) return;
    setRawOpen(false);
    setPastDrawerOpen(false);
  }, [focusMode]);

  const write = async () => {
    setShowLocalWriterBlocker(false);
    if (!isGenerationReadyStatus(localWriterStatus)) {
      const refreshed = await runReadinessProbe();
      if (!isGenerationReadyStatus(refreshed)) {
        setShowLocalWriterBlocker(true);
        return;
      }
    }
    setLoading(true);
    genEventsReceivedRef.current = false;
    setGenProgress(INITIAL_GENERATION_PROGRESS);
    setGenIndeterminate(false);
    setError("");
    setPersistWarning("");
    setGenerationFailure(null);
    setEmptyActivityMessage("");
    setEmptyActivityHint("");
    EventsOff(KATHA_GENERATION_PROGRESS);
    let offGenProgress: (() => void) | undefined;
    try {
      offGenProgress = EventsOn(KATHA_GENERATION_PROGRESS, (...args: unknown[]) => {
        const raw = args[0];
        if (!raw || typeof raw !== "object") {
          return;
        }
        const p = raw as Record<string, unknown>;
        const progressNum =
          typeof p.progress === "number" && Number.isFinite(p.progress) ? p.progress : 0;
        genEventsReceivedRef.current = true;
        setGenIndeterminate(false);
        if (p.stage === "save_failed") {
          setPersistWarning(
            "Katha wrote this chapter, but could not save it locally.",
          );
        }
        setGenProgress({
          stage: typeof p.stage === "string" ? p.stage : "unknown",
          label: typeof p.label === "string" ? p.label : "Working…",
          progress: progressNum,
          detail: typeof p.detail === "string" ? p.detail : undefined,
          current:
            typeof p.current === "number" && Number.isFinite(p.current) ? p.current : undefined,
          total: typeof p.total === "number" && Number.isFinite(p.total) ? p.total : undefined,
        });
      });
      const fromISO = customFrom ? new Date(customFrom).toISOString() : "";
      const toISO = customTo ? new Date(customTo).toISOString() : "";
      const result = toEntry(await WriteKatha(preset, fromISO, toISO, ""));
      setRevealStage(1);
      setRevealToken((n) => n + 1);
      const prevId = activeRef.current?.id;
      if (prevId && prevId !== result.id) {
        setChapterPageDirection(
          pageTurnSignBetweenChapters(prevId, result.id, chapterSummariesRef.current),
        );
      }
      setActive(result);
      await reloadChapterSummaries();
      window.requestAnimationFrame(() => {
        chapterTopRef.current?.scrollIntoView({ behavior: "smooth", block: "start" });
      });
    } catch (e) {
      const text = `${e}`;
      const failure = parseGenerationFailure(text);
      if (failure) {
        setGenerationFailure(failure);
        return;
      }
      if (
        text.includes("SOURCE_ONBOARDING_REQUIRED") ||
        text.includes("GITHUB_ONBOARDING_REQUIRED")
      ) {
        setShowSetupScreen(true);
        setError("Connect GitHub or GitLab to generate your Katha.");
      } else if (text.includes("NO_GITHUB_ACTIVITY")) {
        setEmptyActivityMessage("GitHub is connected, but I couldn't find activity for this range.");
        setEmptyActivityHint(DEFAULT_EMPTY_ACTIVITY_HINT);
      } else if (text.includes("NO_GITLAB_OWNED_ACTIVITY")) {
        setEmptyActivityMessage(
          "Katha found activity in these projects, but none of it was clearly authored by your GitLab identity.",
        );
        setEmptyActivityHint(
          "• Try another date range\n• Check your GitLab account email\n• Add an additional commit email in GitLab setup if your commits use a different address",
        );
      } else if (text.includes("NO_GITLAB_ACTIVITY")) {
        if (preset === "custom" && (customFrom || customTo)) {
          setEmptyActivityMessage(
            "No recent activity detected. Try widening your date range, or pick a preset range.",
          );
        } else {
          setEmptyActivityMessage(
            "No recent activity detected. This project may not have recent events in GitLab for this period.",
          );
        }
        setEmptyActivityHint(DEFAULT_EMPTY_ACTIVITY_HINT);
      } else if (text.includes("GITHUB_RATE_LIMIT")) {
        setError("GitHub asked us to slow down. Try again later.");
      } else if (text.includes("GITLAB_RATE_LIMIT")) {
        setError("GitLab asked us to slow down. Try again later.");
      } else if (
        text.includes("GITHUB_AUTH_FAILED") ||
        text.includes("GITLAB_AUTH_FAILED")
      ) {
        setShowSetupScreen(true);
        setError("Your source token is no longer valid. Reconnect in setup.");
      } else {
        setError(text.trim() ? text : "Generation failed. Please try again.");
      }
    } finally {
      offGenProgress?.();
      EventsOff(KATHA_GENERATION_PROGRESS);
      setLoading(false);
      setGenProgress(null);
      setGenIndeterminate(false);
      genEventsReceivedRef.current = false;
    }
  };

  const copyKatha = useCallback(async () => {
    if (!active) return;
    const text = buildKathaMarkdown(active);
    try {
      await navigator.clipboard.writeText(text);
    } catch {
      setError("Could not copy to clipboard.");
    }
  }, [active]);

  const exportMarkdown = useCallback(() => {
    if (!active) return;
    window.alert(
      "Export to file will arrive in a future build. For now, use Copy and paste into your notes app.",
    );
  }, [active]);

  const runSetup = useCallback(async () => {
    setSetupInProgress(true);
    setSetupStepIndex(0);
    setSetupActiveMessage("Looking for Ollama on your system…");
    let offProgress: (() => void) | undefined;
    try {
      EventsOff("katha:setup-progress");
      offProgress = EventsOn("katha:setup-progress", (...args: unknown[]) => {
        const raw = args[0] as SetupStatus;
        setSetupStatus(raw);
        if (raw.progressMessage) {
          setSetupActiveMessage(raw.progressMessage);
        }
      });
      const status = (await RunSetup(DEFAULT_SETUP_MODEL)) as SetupStatus;
      setSetupStatus(status);
      if (status.progressMessage) {
        setSetupActiveMessage(status.progressMessage);
      }
      if (status.testPassed) {
        setLocalWriterStatus("ready");
        const checkedAt = new Date().toISOString();
        setLocalWriterMeta({
          modelName: status.modelName ?? "",
          endpoint: localWriterMeta?.endpoint ?? "",
          lastCheckedAt: checkedAt,
        });
        writeReadyCache({
          ready: true,
          checkedAt,
          modelName: status.modelName ?? "",
          endpoint: localWriterMeta?.endpoint ?? "",
        });
        setShowLocalWriterBlocker(false);
        if (startupContextRef.current) {
          startupContextRef.current = {
            ...startupContextRef.current,
            setupCompleted: true,
          };
        }
      }
      if (!status.needsOnboarding && status.testPassed) {
        await reloadChapterSummaries();
      }
    } catch (e) {
      setSetupStatus((prev) => ({
        installed: prev?.installed ?? false,
        running: prev?.running ?? false,
        modelAvailable: prev?.modelAvailable ?? false,
        testPassed: false,
        testPreview: prev?.testPreview ?? "",
        currentStep: "Checking Ollama",
        errorMessage: "I couldn't finish local AI setup yet.",
        actionableMessage:
          "Please retry setup. If this keeps happening, open details and share the error.",
        details: `${e}`,
        setupCompleted: false,
        modelName: DEFAULT_SETUP_MODEL,
        needsOnboarding: true,
        isAutoStart: false,
        errorCode: "unknown",
        progressMessage: "Still warming up...",
        suggestedActions: [
          "Try opening Ollama manually.",
          "Click Check Again to rerun setup.",
        ],
        canOpenOllama: true,
        localAIReady: false,
        githubConnected: prev?.githubConnected ?? false,
        selectedDefaultRange: prev?.selectedDefaultRange ?? "weekly",
        githubUsername: prev?.githubUsername ?? "",
        githubAvatarUrl: prev?.githubAvatarUrl ?? "",
        sampleActivityCount: prev?.sampleActivityCount ?? 0,
        accessibleReposCount: prev?.accessibleReposCount ?? 0,
      }));
    } finally {
      offProgress?.();
      setSetupStepIndex(5);
      setSetupInProgress(false);
    }
  }, [localWriterMeta?.endpoint, reloadChapterSummaries]);

  const runModelTest = useCallback(async () => {
    setSetupModelTesting(true);
    setSetupActiveMessage("Testing a short Katha...");
    try {
      const status = (await RunModelTest()) as SetupStatus;
      setSetupStatus(status);
      if (status.progressMessage) {
        setSetupActiveMessage(status.progressMessage);
      }
      if (status.testPassed) {
        setLocalWriterStatus("ready");
        const checkedAt = new Date().toISOString();
        setLocalWriterMeta((prev) => ({
          modelName: status.modelName ?? prev?.modelName ?? "",
          endpoint: prev?.endpoint ?? "",
          lastCheckedAt: checkedAt,
        }));
        writeReadyCache({
          ready: true,
          checkedAt,
          modelName: status.modelName ?? "",
          endpoint: localWriterMeta?.endpoint ?? "",
        });
        setShowLocalWriterBlocker(false);
      }
      if (!status.needsOnboarding && status.testPassed) {
        await reloadChapterSummaries();
      }
    } catch (e) {
      setError(`${e}`);
    } finally {
      setSetupModelTesting(false);
    }
  }, [localWriterMeta?.endpoint, reloadChapterSummaries]);

  const verifyGitLab = useCallback(
    async (args: {
      host: string;
      token: string;
      scope: string;
      groupPath: string;
      projectPaths: string;
      includeArchived: boolean;
      includeMergeRequests: boolean;
      includeIssues: boolean;
      commitEmailAliases: string;
    }) => {
      setGitLabVerifying(true);
      try {
        const result = (await VerifyGitLabToken(
          args.host,
          args.token,
          args.scope,
          args.groupPath,
          args.projectPaths,
          args.includeArchived,
          args.includeMergeRequests,
          args.includeIssues,
          args.commitEmailAliases ?? "",
        )) as GitLabVerificationResult;
        setGitLabVerification(result);
        if (result.connected) {
          try {
            await SetSelectedDefaultRange("weekly");
          } catch {
            /* ignore */
          }
          setPreset("weekly");
        }
        const status = (await GetSetupStatus()) as SetupStatus;
        setSetupStatus(status);
        if (result.connected && startupContextRef.current) {
          startupContextRef.current = {
            ...startupContextRef.current,
            gitlabConnected: true,
          };
        }
        if (result.connected) {
          setShowSetupScreen(status.needsOnboarding);
        } else {
          setShowSetupScreen(true);
        }
      } catch (e) {
        setGitLabVerification({
          connected: false,
          host: "",
          username: "",
          avatarUrl: "",
          sampleActivityCount: 0,
          accessibleProjectsCount: 0,
          errorMessage: "Could not verify GitLab. Check host and token.",
          details: `${e}`,
        });
        setShowSetupScreen(true);
      } finally {
        setGitLabVerifying(false);
      }
    },
    [],
  );

  const verifyGitHub = useCallback(async (token: string) => {
    setGitHubVerifying(true);
    try {
      const result = (await VerifyGitHubToken(token)) as GitHubVerificationResult;
      setGitHubVerification(result);
      if (result.connected) {
        try {
          await SetSelectedDefaultRange("weekly");
        } catch {
          /* ignore persist errors; startup still defaults range */
        }
        setPreset("weekly");
      }
      const status = (await GetSetupStatus()) as SetupStatus;
      setSetupStatus(status);
      if (result.connected && startupContextRef.current) {
        startupContextRef.current = {
          ...startupContextRef.current,
          githubConnected: true,
        };
      }
      if (result.connected) {
        setShowSetupScreen(status.needsOnboarding);
      } else {
        setShowSetupScreen(true);
      }
    } catch (e) {
      setGitHubVerification({
        connected: false,
        username: "",
        avatarUrl: "",
        sampleActivityCount: 0,
        accessibleReposCount: 0,
        errorMessage: "I couldn't reach GitHub. Check your internet connection.",
        details: `${e}`,
      });
      setShowSetupScreen(true);
    } finally {
      setGitHubVerifying(false);
    }
  }, []);

  const removeGitHubToken = useCallback(async () => {
    await RemoveGitHubToken();
    setGitHubVerification(null);
    const status = (await GetSetupStatus()) as SetupStatus;
    setSetupStatus(status);
    if (startupContextRef.current) {
      startupContextRef.current = {
        ...startupContextRef.current,
        githubConnected: false,
      };
    }
    setShowSetupScreen(true);
  }, []);

  const removeGitLabToken = useCallback(async () => {
    await RemoveGitLabToken();
    setGitLabVerification(null);
    const status = (await GetSetupStatus()) as SetupStatus;
    setSetupStatus(status);
    if (startupContextRef.current) {
      startupContextRef.current = {
        ...startupContextRef.current,
        gitlabConnected: false,
      };
    }
    setShowSetupScreen(true);
  }, []);

  const applyPreset = useCallback(async (value: RangePreset) => {
    setPreset(value);
    try {
      await SetSelectedDefaultRange(value);
    } catch (e) {
      setError(`${e}`);
    }
  }, []);

  const dismissSetup = useCallback(() => {
    const ctx = startupContextRef.current;
    if (ctx && !ctx.githubConnected && !ctx.gitlabConnected) {
      return;
    }
    setShowSetupScreen(false);
  }, []);

  const ollamaReachDisplay = (() => {
    const e = (localWriterMeta?.endpoint || "").trim();
    if (!e) return "127.0.0.1:11434";
    return e.replace(/^https?:\/\//, "").replace(/\/$/, "");
  })();

  const storyAlerts = (
    <>
      {showLocalWriterBlocker && !loading ? (
        <motion.div
          initial={{ opacity: 0, y: -6 }}
          animate={{ opacity: 1, y: 0 }}
          role="alert"
          className="mb-6 rounded-2xl border border-amber-200 bg-amber-50 px-4 py-3 text-sm text-amber-900"
        >
          <p className="font-semibold">
            {localWriterStatus === "model_missing"
              ? "Local writer is running, but qwen3:8b is not installed yet."
              : localWriterStatus === "not_installed"
                ? "Katha could not reach Ollama and did not find the Ollama CLI in this app's environment."
                : localWriterStatus === "not_running"
                  ? `Katha could not reach Ollama at ${ollamaReachDisplay}.`
                  : localWriterStatus === "endpoint_unreachable"
                    ? `Katha could not reach Ollama at ${ollamaReachDisplay}. Check your configured endpoint.`
                  : "Local writer is not ready yet."}
          </p>
          <p className="mt-1 text-xs leading-relaxed text-amber-900/90">
            {localWriterStatus === "model_missing"
              ? "Open Local AI setup to download the model, or try again once it's installed."
              : localWriterStatus === "not_installed" ||
                  localWriterStatus === "not_running" ||
                  localWriterStatus === "endpoint_unreachable"
                ? "Open Local AI setup to install or start the server, then use Retry check below once Ollama is running."
                : "Open setup or try again once Ollama is running."}
          </p>
          <div className="mt-2 flex flex-wrap gap-1.5">
            <button
              type="button"
              onClick={() => setShowSetupScreen(true)}
              className="rounded-xl bg-amber-700 px-3 py-1.5 text-xs font-semibold text-white"
            >
              Open Local AI setup
            </button>
            <button
              type="button"
              onClick={() => void runReadinessProbe()}
              className="rounded-xl border border-amber-300 bg-white px-3 py-1.5 text-xs font-semibold text-amber-800"
            >
              Retry check
            </button>
            <button
              type="button"
              onClick={() => setShowLocalWriterBlocker(false)}
              className="rounded-xl border border-amber-200 bg-transparent px-3 py-1.5 text-xs font-semibold text-amber-800/80"
            >
              Dismiss
            </button>
          </div>
        </motion.div>
      ) : null}
      {error && (
        <motion.div
          initial={{ opacity: 0, y: -6 }}
          animate={{ opacity: 1, y: 0 }}
          role="alert"
          className="mb-6 rounded-2xl border border-rose-200 bg-rose-50 px-4 py-3 text-sm text-rose-800"
        >
          {error}
        </motion.div>
      )}
      {!loading && persistWarning && (
        <motion.div
          initial={{ opacity: 0, y: -6 }}
          animate={{ opacity: 1, y: 0 }}
          role="status"
          className="mb-6 rounded-2xl border border-amber-200 bg-amber-50 px-4 py-3 text-sm text-amber-950"
        >
          <p>{persistWarning}</p>
          <button
            type="button"
            onClick={() => setPersistWarning("")}
            className="mt-2 text-xs font-semibold text-amber-800 underline-offset-2 hover:underline"
          >
            Dismiss
          </button>
        </motion.div>
      )}
      {!loading && emptyActivityMessage && (
        <motion.div
          initial={{ opacity: 0, y: -6 }}
          animate={{ opacity: 1, y: 0 }}
          className="mb-6 rounded-2xl border border-amber-200 bg-amber-50 px-4 py-3 text-sm text-amber-900"
        >
          <p className="font-semibold">{emptyActivityMessage}</p>
          <p className="mt-2 whitespace-pre-line">
            {emptyActivityHint.trim() ? emptyActivityHint : DEFAULT_EMPTY_ACTIVITY_HINT}
          </p>
        </motion.div>
      )}
      {!loading && generationFailure && (
        <motion.div
          initial={{ opacity: 0, y: -6 }}
          animate={{ opacity: 1, y: 0 }}
          role="alert"
          className="mb-6 rounded-xl border border-rose-200/70 bg-rose-50/60 px-4 py-3 text-sm text-rose-900"
        >
          <p className="text-sm font-semibold leading-snug">{generationFailure.title}</p>
          <p className="mt-1 text-xs leading-relaxed text-rose-900/90">
            {generationFailure.message}
          </p>
          <div className="mt-2 grid gap-0.5 text-xs text-rose-900/85 sm:grid-cols-2">
            {generationFailure.details?.failedStage ? (
              <p>
                <span className="font-semibold">Failed stage:</span>{" "}
                {generationFailure.details.failedStage}
              </p>
            ) : null}
            <p>
              <span className="font-semibold">Reason:</span> {generationFailure.reason}
            </p>
          </div>
          {generationFailure.details?.validationReasons?.length ? (
            <p className="mt-2 line-clamp-2 text-xs text-rose-900/80">
              {generationFailure.details.validationReasons.join(" · ")}
            </p>
          ) : null}
          <p className="mt-1 text-xs text-rose-900/80">{friendlyFailureAction(generationFailure.code)}</p>
          {generationFailure.suggestedAction ? (
            <p className="mt-1 text-xs text-rose-900/85">{generationFailure.suggestedAction}</p>
          ) : null}
          <div className="mt-2 flex flex-wrap gap-1.5">
            <button
              type="button"
              onClick={() => void write()}
              className="rounded-xl bg-rose-700 px-3 py-1.5 text-xs font-semibold text-white"
            >
              Try again
            </button>
            <button
              type="button"
              onClick={() => setShowSetupScreen(true)}
              className="rounded-xl border border-rose-300 bg-white px-3 py-1.5 text-xs font-semibold text-rose-700"
            >
              Open Local AI setup
            </button>
          </div>
          {generationFailure.details ? (
            <div className="mt-2 overflow-hidden rounded-lg border border-rose-200/80 bg-white/80">
              <dl className="grid grid-cols-1 divide-y divide-rose-100 text-[11px] leading-snug text-rose-950 sm:grid-cols-2 sm:divide-x sm:divide-y-0">
                {(() => {
                  const det = generationFailure.details;
                  const s3 = stage3PromptCharsFromDetails(det ?? undefined);
                  const promptRows: [string, string][] =
                    s3 != null
                      ? [
                          ["Stage 3 prompt (system+user)", `${s3} chars`],
                          ["Pipeline total (all stages)", `${det!.promptChars} chars`],
                        ]
                      : [["Pipeline prompt (all stages)", `${det!.promptChars} chars`]];
                  const parseDiag =
                    generationFailure.code === "json_parse_failed"
                      ? findJsonParseStageDiagnostics(det!)
                      : null;
                  const rawParse = (det!.parseError || det!.rawError || "").trim();
                  const parseErrLine =
                    generationFailure.code === "json_parse_failed" && !rawParse
                      ? "No parse error recorded for this stage"
                      : rawParse || "n/a";
                  const rows: [string, string][] = [
                    ["Provider", det!.provider || "Ollama"],
                    ["Model", det!.modelName || "unknown"],
                    ["Activities", `${det!.activityCount}`],
                    ["Repos", `${det!.repoCount ?? "n/a"}`],
                    ["Selected commits", `${det!.selectedCommits ?? "n/a"}`],
                    ...promptRows,
                    ["Duration", `${det!.durationMs} ms`],
                    ["Failure", det!.errorType || generationFailure.code],
                    ["Parse error", parseErrLine],
                    ["Retries", `${det!.retryCount ?? 0}`],
                    ["Validation", det!.validationResult || "n/a"],
                    [
                      "Validation reasons",
                      (det!.validationReasons ?? []).join("; ") || "n/a",
                    ],
                  ];
                  if (parseDiag) {
                    rows.push(
                      ["Raw model output (preview)", parseDiag.rawModelOutputPreview || "n/a"],
                      ["Extracted JSON (preview)", parseDiag.extractedJsonPreview || "n/a"],
                      ["Detected thinking block", parseDiag.detectedThinkingBlock || "n/a"],
                      ["Detected markdown fence", parseDiag.detectedMarkdownFence || "n/a"],
                      ["Detected JSON candidate", parseDiag.detectedJsonCandidate || "n/a"],
                    );
                    const norm = parseDiag.normalization;
                    if (norm) {
                      rows.push([
                        "Normalization (removed dup paras / near / list)",
                        `${norm.removedDuplicateParagraphs} / ${norm.removedNearDuplicateParagraphs} / ${norm.removedDuplicateListItems}`,
                      ]);
                      if (norm.fieldsChanged?.length) {
                        rows.push(["Normalization fields changed", norm.fieldsChanged.join(", ")]);
                      }
                      if (norm.removedContentPreviews?.length) {
                        rows.push([
                          "Normalization removed previews",
                          norm.removedContentPreviews.slice(0, 4).join(" | "),
                        ]);
                      }
                    }
                  }
                  return rows.map(([label, value]) => (
                    <div key={label} className="px-3 py-2">
                      <dt className="font-semibold text-rose-900/80">{label}</dt>
                      <dd className="mt-0.5 break-words text-rose-950">{value}</dd>
                    </div>
                  ));
                })()}
              </dl>
            </div>
          ) : null}
        </motion.div>
      )}
    </>
  );

  /** Identity + post-generation reveal only — never draft scope (preset / custom dates). */
  const activeChapterPresentationKey =
    active && !loading ? `${active.id}-${revealToken}` : "";

  return (
    <AppShell>
      <AnimatePresence mode="wait" initial={false}>
        {showSetupScreen ? (
            <motion.div
              key="setup-screen"
              initial={{ opacity: 0 }}
              animate={{ opacity: 1 }}
              exit={{ opacity: 0, scale: 0.98 }}
              transition={{ duration: 0.3, ease: "easeOut" }}
              className="mx-auto w-full pt-2"
            >
              <SetupScreen
                status={setupStatus}
                inProgress={setupInProgress}
                activeIndex={setupStepIndex}
                activeMessage={setupStatus?.progressMessage || setupActiveMessage}
                onSetup={() => void runSetup()}
                onRetry={() => void runSetup()}
                onTestAgain={() => void runModelTest()}
                testingModel={setupModelTesting}
                onDismissSetup={dismissSetup}
                onVerifyGitHub={(token) => void verifyGitHub(token)}
                onOpenGitHubTokenSettings={() => void OpenGitHubTokenSettings()}
                onRemoveGitHubToken={() => void removeGitHubToken()}
                onVerifyGitLab={(args) => void verifyGitLab(args)}
                onRemoveGitLabToken={() => void removeGitLabToken()}
                githubVerification={githubVerification}
                githubVerifying={githubVerifying}
                gitlabVerification={gitlabVerification}
                gitlabVerifying={gitlabVerifying}
                localAIDiagnostics={localAIDiagnostics}
                onRecheckLocalWriter={() => void recheckLocalWriterForSetup()}
                setupProbeBusy={setupProbeBusy}
              />
            </motion.div>
          ) : (
            <motion.div
              key="main-app"
              initial={{ opacity: 0 }}
              animate={{ opacity: 1 }}
              exit={{ opacity: 0, scale: 0.98 }}
              transition={{ duration: 0.28, ease: "easeOut" }}
            >
              <div
                className={`grid items-start gap-x-10 gap-y-0 xl:gap-x-12 ${focusMode ? "xl:grid-cols-1" : "xl:grid-cols-[minmax(0,1fr)_min(200px,18vw)]"}`}
              >
                <div className="min-w-0 mx-auto w-full max-w-4xl xl:col-start-1 xl:row-start-1">
                  <KathaHeader
                    version={appSemVer}
                    trailing={
                      active && !showSetupScreen ? (
                        <ChapterJournalActions
                          onOpenSetup={() => setShowSetupScreen(true)}
                          onCopy={copyKatha}
                          onToggleRaw={() => setRawOpen((o) => !o)}
                          rawOpen={rawOpen}
                          onToggleFocus={() => setFocusMode((v) => !v)}
                          focusMode={focusMode}
                        />
                      ) : null
                    }
                  />
                </div>

                <div className="min-w-0 mx-auto w-full max-w-4xl xl:col-start-1 xl:row-start-2">
                  {storyAlerts}
                  {loading && active ? (
                    <GenerationLoadingCard
                      progress={genProgress ?? INITIAL_GENERATION_PROGRESS}
                      indeterminate={genIndeterminate}
                    />
                  ) : null}
                  {!active ? (
                    <AnimatePresence initial={false} mode="wait">
                      <motion.div key="empty-story" {...sceneTransition}>
                        <EmptyStoryState
                          onGenerate={write}
                          loading={loading}
                          progress={loading ? genProgress ?? INITIAL_GENERATION_PROGRESS : null}
                          preset={preset}
                          onPresetChange={(v) => void applyPreset(v)}
                          customFrom={customFrom}
                          customTo={customTo}
                          onCustomFromChange={setCustomFrom}
                          onCustomToChange={setCustomTo}
                          onOpenSetup={() => setShowSetupScreen(true)}
                          onOpenPastChapters={() => setPastDrawerOpen(true)}
                          showPastChaptersLink={chapterSummaries.length > 0}
                          localWriterStatus={localWriterStatus}
                          onRetryLocalWriter={() => void runReadinessProbe()}
                        />
                      </motion.div>
                    </AnimatePresence>
                  ) : null}
                  {active && !loading ? (
                    <>
                      <ChapterRenderBoundary
                        resetKey={activeChapterPresentationKey}
                        onRetry={() => void write()}
                      >
                        <div ref={chapterTopRef}>
                          <ChapterPageTransition
                            chapterId={active.id}
                            direction={chapterPageDirection}
                          >
                            <ChapterHero
                              entry={active}
                              revealStage={revealStage}
                              focusMode={focusMode}
                            />
                            <StorySections
                              entry={active}
                              revealStage={revealStage}
                              focusMode={focusMode}
                            />
                          </ChapterPageTransition>
                        </div>
                      </ChapterRenderBoundary>
                      <ContinueStorySection
                        ref={continueSectionRef}
                        preset={preset}
                        onPresetChange={(v) => void applyPreset(v)}
                        customFrom={customFrom}
                        customTo={customTo}
                        onCustomFromChange={setCustomFrom}
                        onCustomToChange={setCustomTo}
                        loading={loading}
                        onPrimaryAction={() => void write()}
                        progress={loading ? genProgress ?? INITIAL_GENERATION_PROGRESS : null}
                        onOpenSetup={() => setShowSetupScreen(true)}
                        onOpenPastChapters={() => setPastDrawerOpen(true)}
                        showPastChaptersLink={!focusMode && !isXlViewport}
                        localWriterStatus={localWriterStatus}
                        onRetryLocalWriter={() => void runReadinessProbe()}
                      />
                    </>
                  ) : null}
                </div>

                <aside
                  className={`min-w-0 self-start ${focusMode ? "hidden" : "hidden xl:block xl:col-start-2 xl:row-start-2"}`}
                >
                  <div className="xl:sticky xl:top-8">
                    <PastChapters
                      summaries={chapterSummaries}
                      active={active}
                      onSelectChapter={(id) => {
                        void loadChapterById(id).then(() => setRevealStage(4));
                      }}
                    />
                  </div>
                </aside>
              </div>
            </motion.div>
          )}
      </AnimatePresence>

      <PastChaptersDrawer
        open={!focusMode && pastDrawerOpen}
        onClose={() => setPastDrawerOpen(false)}
        summaries={chapterSummaries}
        active={active}
        onSelectChapter={(id) => {
          void loadChapterById(id).then(() => setRevealStage(4));
        }}
      />

      <KathaTimelineDrawer
        open={rawOpen}
        onClose={() => setRawOpen(false)}
        entry={active}
      />

      <WriteNextChapterSticky
        show={Boolean(active) && !loading && !showSetupScreen}
        sectionRef={continueSectionRef}
        observeKey={active?.id}
      />
    </AppShell>
  );
}

export default App;
