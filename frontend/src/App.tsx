import { motion } from "framer-motion";
import { Focus, Settings } from "lucide-react";
import { AnimatePresence } from "./components/ui/AnimatePresence";
import {
  Component,
  type ReactNode,
  useCallback,
  useEffect,
  useMemo,
  useRef,
  useState,
} from "react";
import {
  CheckLocalWriter,
  GetAppVersion,
  GetChapter,
  GetSetupStatus,
  GetSourceProviderState,
  GetStartupContext,
  OpenGitHubTokenSettings,
  RecentChapters,
  RemoveGitHubToken,
  RemoveGitLabToken,
  RunModelTest,
  RunSetup,
  SetActiveSourceProvider,
  SetSelectedDefaultRange,
  SetWriterModel,
  VerifyGitHubToken,
  VerifyGitLabToken,
  WriteKatha,
} from "../wailsjs/go/app/App";
import { EventsOff, EventsOn } from "../wailsjs/runtime/runtime";
import { archiveChapterPlacing } from "./lib/chapterUtils";
import { scrollIntoNestedScrollContainer } from "./lib/scrollIntoNestedContainer";
import { AppShell } from "./components/AppShell";
import { ChapterHero } from "./components/ChapterHero";
import { ChapterPageTransition } from "./components/ChapterPageTransition";
import { ContinueStorySection } from "./components/ContinueStorySection";
import { EmptyStoryState } from "./components/EmptyStoryState";
import { KathaHeader } from "./components/KathaHeader";
import {
  GenerationLoadingCard,
  INITIAL_GENERATION_PROGRESS,
} from "./components/GenerationLoadingCard";
import { PastChapters } from "./components/PastChapters";
import { PastChaptersDrawer } from "./components/PastChaptersDrawer";
import { StorySections } from "./components/StorySections";
import { SettingsDrawer, type SettingsTab } from "./components/settings/SettingsDrawer";
import { SetupScreen } from "./components/setup/SetupScreen";
import { WriteNextChapterSticky } from "./components/WriteNextChapterSticky";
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
  ChapterCarryForward,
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
  SourceProviderState,
} from "./types";

const KATHA_GENERATION_PROGRESS = "katha:generation-progress";

const DEFAULT_EMPTY_ACTIVITY_HINT =
  "Try a wider range, check token repository access, and confirm selected repositories have recent commits, pull requests, or issues.";

const DEFAULT_SETUP_MODEL = "qwen3:8b";
const GENERATION_ERROR_PREFIX = "OLLAMA_GENERATION_FAILED:";

function asStr(v: unknown, fallback = ""): string {
  return typeof v === "string" ? v : fallback;
}

function asNum(v: unknown, fallback = 0): number {
  return typeof v === "number" && Number.isFinite(v) ? v : fallback;
}

function asStringArray(v: unknown): string[] {
  if (!Array.isArray(v)) return [];
  return v.filter((x): x is string => typeof x === "string");
}

function parseCarryForward(v: unknown): ChapterCarryForward | undefined {
  if (!v || typeof v !== "object") return undefined;
  const o = v as Record<string, unknown>;
  const version = asNum(o.version, 0);
  if (version === 2) {
    const out: ChapterCarryForward = {
      version: 2,
      takeaway: asStr(o.takeaway),
      keepGoingWith: asStringArray(o.keepGoingWith),
      whatMovedForward: asStr(o.whatMovedForward),
      whyItMattered: asStr(o.whyItMattered),
      whatToContinue: asStr(o.whatToContinue),
      oneSentence: asStr(o.oneSentence),
      whatMovedForwardLines: asStringArray(o.whatMovedForwardLines),
      whatThisSays: asStr(o.whatThisSays),
    };
    const has =
      (out.takeaway ?? "").trim() !== "" ||
      (out.keepGoingWith?.length ?? 0) > 0 ||
      (out.whatMovedForward ?? "").trim() !== "" ||
      (out.whyItMattered ?? "").trim() !== "" ||
      (out.whatToContinue ?? "").trim() !== "" ||
      (out.oneSentence ?? "").trim() !== "" ||
      (out.whatMovedForwardLines?.length ?? 0) > 0 ||
      (out.whatThisSays ?? "").trim() !== "";
    return has ? out : undefined;
  }
  return undefined;
}

function isRangePreset(v: unknown): v is RangePreset {
  return v === "weekly" || v === "monthly" || v === "ytd" || v === "custom";
}

/** Map Wails / SQLite chapter JSON (journal v3) into `KathaEntry`. */
function toEntry(input: unknown): KathaEntry {
  const s = (input ?? {}) as Record<string, unknown>;
  const rangeRaw = (s.range ?? {}) as Record<string, unknown>;
  const from = asStr(rangeRaw.from || rangeRaw.start);
  const to = asStr(rangeRaw.to || rangeRaw.end);
  const preset: RangePreset = isRangePreset(rangeRaw.preset) ? rangeRaw.preset : "weekly";
  const labelRaw = rangeRaw.label;
  const label =
    typeof labelRaw === "string" && labelRaw.trim().length > 0 ? labelRaw.trim() : undefined;

  const sourceRaw = (s.source ?? {}) as Record<string, unknown>;
  const chapterRaw = (s.chapter ?? {}) as Record<string, unknown>;
  const materialRaw = (s.material ?? {}) as Record<string, unknown>;
  const genRaw = (s.generation ?? {}) as Record<string, unknown>;
  const threadRaw = (materialRaw.thread ?? {}) as Record<string, unknown>;
  const fragmentsRaw = Array.isArray(materialRaw.fragments) ? materialRaw.fragments : [];

  const fragments = fragmentsRaw.map((f) => {
    const fr = (f ?? {}) as Record<string, unknown>;
    return {
      source: asStr(fr.source),
      label: asStr(fr.label),
      details: asStringArray(fr.details),
    };
  });

  const closingRaw = chapterRaw.closingLine;
  const closingLine =
    closingRaw === null || closingRaw === undefined
      ? null
      : typeof closingRaw === "string"
        ? closingRaw
        : null;

  const srcMeta = s.sourceMetadata;
  let sourceMetadata: KathaEntry["sourceMetadata"] = undefined;
  if (srcMeta && typeof srcMeta === "object") {
    const m = srcMeta as Record<string, unknown>;
    sourceMetadata = {
      provider: asStr(m.provider),
      host: asStr(m.host),
      scope: typeof m.scope === "string" ? m.scope : undefined,
    };
  }

  return {
    id: asStr(s.id),
    createdAt: asStr(s.createdAt),
    range: { preset, from, to, label },
    source: {
      provider: asStr(sourceRaw.provider, "github"),
      mainSources: asNum(sourceRaw.mainSources),
      smallerTouches: asNum(sourceRaw.smallerTouches),
      scannedSources: asNum(sourceRaw.scannedSources),
    },
    chapter: {
      number: asNum(chapterRaw.number),
      title: asStr(chapterRaw.title),
      openingLine: asStr(chapterRaw.openingLine),
      body: asStringArray(chapterRaw.body),
      closingLine,
      tags: asStringArray(chapterRaw.tags),
      carryForward: parseCarryForward(chapterRaw.carryForward),
    },
    material: {
      fragments,
      thread: {
        label: asStr(threadRaw.label),
        summary: asStr(threadRaw.summary),
      },
    },
    generation: {
      provider: typeof genRaw.provider === "string" ? genRaw.provider : "ollama",
      modelName: asStr(genRaw.modelName),
      tone: typeof genRaw.tone === "string" ? genRaw.tone : undefined,
      diagnostics:
        genRaw.diagnostics && typeof genRaw.diagnostics === "object"
          ? (genRaw.diagnostics as GenerationDiagnostics)
          : undefined,
    },
    sourceMetadata,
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
      return "Try again — the model returned JSON Katha could not turn into a full chapter.";
    case "empty_response":
      return "Try again.";
    case "quality_check_failed":
      return "Try again or use a smaller date range so the chapter stays grounded.";
    default:
      return "Try again.";
  }
}

function isGenerationReadyStatus(status: LocalWriterStatus): boolean {
  return status === "ready" || status === "server_running_cli_missing";
}

function chapterPromptCharsFromDetails(d: GenerationDiagnostics | undefined): number | null {
  if (d?.stage1 && typeof d.stage1.promptChars === "number") return d.stage1.promptChars;
  if (!d?.stages?.length) return null;
  const s = d.stages.find(
    (x) => x.stage === "chapter" || x.stage === "generate:chapter",
  );
  return typeof s?.promptChars === "number" ? s.promptChars : null;
}

function findJsonParseStageDiagnostics(
  det: GenerationDiagnostics,
): GenerationStageDiagnostics | null {
  const s1 = det.stage1;
  if (
    s1 &&
    (s1.parseError ||
      (s1.rawModelOutputPreview && s1.rawModelOutputPreview.length > 0) ||
      (s1.extractedJsonPreview && s1.extractedJsonPreview.length > 0))
  ) {
    return s1;
  }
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
  const [settingsOpen, setSettingsOpen] = useState(false);
  const [settingsInitialTab, setSettingsInitialTab] = useState<SettingsTab>("sources");
  const [settingsSourceToken, setSettingsSourceToken] = useState("");
  const [activeSourceProvider, setActiveSourceProvider] = useState("");
  const [writerModelApplyError, setWriterModelApplyError] = useState("");
  const [showLocalWriterBlocker, setShowLocalWriterBlocker] = useState(false);
  const [sourceActionToast, setSourceActionToast] = useState<string | null>(null);
  const sourceToastTimerRef = useRef<ReturnType<typeof setTimeout> | null>(null);
  const chapterTopRef = useRef<HTMLDivElement>(null);
  const activeRef = useRef<KathaEntry | null>(null);
  const chapterSummariesRef = useRef<ChapterSummary[]>([]);
  const continueSectionRef = useRef<HTMLElement | null>(null);
  const startupContextRef = useRef<{
    setupCompleted: boolean;
    githubConnected: boolean;
    gitlabConnected: boolean;
    activeSourceProvider: string;
    modelName: string;
    endpoint: string;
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

  const handleArchiveChanged = useCallback(async () => {
    const prevActiveId = activeRef.current?.id ?? null;
    const list = await reloadChapterSummaries();
    if (prevActiveId && !list.some((s) => s.id === prevActiveId)) {
      if (list.length === 0) {
        setActive(null);
      } else {
        try {
          await loadChapterById(list[0].id);
        } catch (e) {
          setError(`${e}`);
          setActive(null);
        }
      }
    }
  }, [reloadChapterSummaries, loadChapterById]);

  const handleSelectArchiveChapter = useCallback(
    async (id: string) => {
      try {
        await loadChapterById(id);
        setRevealStage(4);
        setSettingsOpen(false);
        setPastDrawerOpen(false);
      } catch (e) {
        setError(`${e}`);
      }
    },
    [loadChapterById],
  );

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
        const raw = ctx as { activeSourceProvider?: string };
        const asp = typeof raw.activeSourceProvider === "string" ? raw.activeSourceProvider : "";
        startupContextRef.current = {
          setupCompleted: ctx.setupCompleted,
          githubConnected: ctx.githubConnected,
          gitlabConnected: ctx.gitlabConnected,
          activeSourceProvider: asp,
          modelName: ctx.modelName ?? "",
          endpoint: ctx.ollamaEndpoint ?? "",
        };
        setActiveSourceProvider(asp);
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
    setPastDrawerOpen(false);
  }, [focusMode]);

  const showSourceActionToast = useCallback((message: string) => {
    if (sourceToastTimerRef.current) {
      window.clearTimeout(sourceToastTimerRef.current);
      sourceToastTimerRef.current = null;
    }
    setSourceActionToast(message);
    sourceToastTimerRef.current = window.setTimeout(() => {
      setSourceActionToast(null);
      sourceToastTimerRef.current = null;
    }, 3800);
  }, []);

  useEffect(
    () => () => {
      if (sourceToastTimerRef.current) window.clearTimeout(sourceToastTimerRef.current);
    },
    [],
  );

  const write = async () => {
    setShowLocalWriterBlocker(false);
    let sourceOk = Boolean(
      setupStatus?.githubConnected ||
        setupStatus?.gitlabConnected ||
        startupContextRef.current?.githubConnected ||
        startupContextRef.current?.gitlabConnected,
    );
    try {
      const fresh = (await GetSetupStatus()) as SetupStatus;
      setSetupStatus(fresh);
      sourceOk = Boolean(fresh.githubConnected || fresh.gitlabConnected);
    } catch {
      /* keep sourceOk from state + startup ref */
    }
    if (!sourceOk) {
      setShowSetupScreen(true);
      setError("Connect GitHub or GitLab before generating your Katha.");
      return;
    }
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
        const incoming =
          typeof p.progress === "number" && Number.isFinite(p.progress) ? p.progress : 0;
        genEventsReceivedRef.current = true;
        setGenIndeterminate(false);
        if (p.stage === "save_failed") {
          setPersistWarning(
            "Katha wrote this chapter, but could not save it locally.",
          );
        }
        setGenProgress((prev) => {
          const prevPct =
            prev && typeof prev.progress === "number" && Number.isFinite(prev.progress)
              ? prev.progress
              : 0;
          // Backend pipeline stages often omit `progress` (0 in JSON). Do not let those
          // events wipe the bar after curating_evidence (e.g. 18–24%) already advanced it.
          const progress = Math.max(prevPct, incoming);
          return {
            stage: typeof p.stage === "string" ? p.stage : "unknown",
            label: typeof p.label === "string" ? p.label : "Working…",
            progress,
            detail: typeof p.detail === "string" ? p.detail : undefined,
            current:
              typeof p.current === "number" && Number.isFinite(p.current) ? p.current : undefined,
            total: typeof p.total === "number" && Number.isFinite(p.total) ? p.total : undefined,
          };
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
        const top = chapterTopRef.current;
        if (top) scrollIntoNestedScrollContainer(top, { behavior: "smooth" });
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

  const refreshActiveSourceFromBackend = useCallback(async () => {
    try {
      const sp = (await GetSourceProviderState()) as unknown as SourceProviderState;
      const a = (sp.active ?? "").trim();
      setActiveSourceProvider(a);
      if (startupContextRef.current) {
        startupContextRef.current = { ...startupContextRef.current, activeSourceProvider: a };
      }
    } catch {
      /* ignore */
    }
  }, []);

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
          void refreshActiveSourceFromBackend();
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
    [refreshActiveSourceFromBackend],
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
        void refreshActiveSourceFromBackend();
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
  }, [refreshActiveSourceFromBackend]);

  const removeGitHubToken = useCallback(async () => {
    await RemoveGitHubToken();
    setGitHubVerification(null);
    const status = (await GetSetupStatus()) as SetupStatus;
    setSetupStatus(status);
    const noSource = !status.githubConnected && !status.gitlabConnected;
    if (startupContextRef.current) {
      startupContextRef.current = {
        ...startupContextRef.current,
        githubConnected: false,
      };
    }
    void refreshActiveSourceFromBackend();
    showSourceActionToast(
      noSource ? "All sources disconnected from this Mac." : "GitHub unlinked from this Mac.",
    );
    setShowSetupScreen(noSource);
    if (noSource) setSettingsOpen(false);
  }, [refreshActiveSourceFromBackend, showSourceActionToast]);

  const removeGitLabToken = useCallback(async () => {
    await RemoveGitLabToken();
    setGitLabVerification(null);
    const status = (await GetSetupStatus()) as SetupStatus;
    setSetupStatus(status);
    const noSource = !status.githubConnected && !status.gitlabConnected;
    if (startupContextRef.current) {
      startupContextRef.current = {
        ...startupContextRef.current,
        gitlabConnected: false,
      };
    }
    void refreshActiveSourceFromBackend();
    showSourceActionToast(
      noSource ? "All sources disconnected from this Mac." : "GitLab unlinked from this Mac.",
    );
    setShowSetupScreen(noSource);
    if (noSource) setSettingsOpen(false);
  }, [refreshActiveSourceFromBackend, showSourceActionToast]);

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

  const openLocalWriterSettings = useCallback(() => {
    const ctx = startupContextRef.current;
    if (ctx?.githubConnected || ctx?.gitlabConnected) {
      setSettingsInitialTab("local");
      setSettingsOpen(true);
    } else {
      setShowSetupScreen(true);
    }
  }, []);

  const handleActiveSourceChange = useCallback(
    async (provider: "github" | "gitlab") => {
      try {
        await SetActiveSourceProvider(provider);
        setActiveSourceProvider(provider);
        if (startupContextRef.current) {
          startupContextRef.current = { ...startupContextRef.current, activeSourceProvider: provider };
        }
      } catch (e) {
        setError(`${e}`);
      }
    },
    [],
  );

  const applyWriterModelFromSettings = useCallback(async (model: string): Promise<boolean> => {
    try {
      await SetWriterModel(model);
      setWriterModelApplyError("");
      if (startupContextRef.current) {
        startupContextRef.current = { ...startupContextRef.current, modelName: model };
      }
      const probe = await CheckLocalWriter();
      applyCheckLocalWriterResult(probe);
      return true;
    } catch (e) {
      setWriterModelApplyError(`${e}`);
      return false;
    }
  }, [applyCheckLocalWriterResult]);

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
              onClick={() => void openLocalWriterSettings()}
              className="rounded-xl bg-amber-700 px-3 py-1.5 text-xs font-semibold text-white"
            >
              Local writer settings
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
              onClick={() => void openLocalWriterSettings()}
              className="rounded-xl border border-rose-300 bg-white px-3 py-1.5 text-xs font-semibold text-rose-700"
            >
              Local writer settings
            </button>
          </div>
          {generationFailure.details ? (
            <div className="mt-2 overflow-hidden rounded-lg border border-rose-200/80 bg-white/80">
              <dl className="grid grid-cols-1 divide-y divide-rose-100 text-[11px] leading-snug text-rose-950 sm:grid-cols-2 sm:divide-x sm:divide-y-0">
                {(() => {
                  const det = generationFailure.details;
                  const chPrompt = chapterPromptCharsFromDetails(det ?? undefined);
                  const promptRows: [string, string][] =
                    chPrompt != null
                      ? [
                          ["Chapter prompt (system+user)", `${chPrompt} chars`],
                          ["Pipeline total (logged chars)", `${det!.promptChars} chars`],
                        ]
                      : [["Pipeline prompt (logged chars)", `${det!.promptChars} chars`]];
                  const parseDiag =
                    generationFailure.code === "json_parse_failed"
                      ? findJsonParseStageDiagnostics(det!)
                      : null;
                  const rawParse = (
                    det!.parseError ||
                    det!.stage1?.parseError ||
                    det!.jsonRepair?.parseError ||
                    det!.rawError ||
                    ""
                  ).trim();
                  const parseErrLine =
                    generationFailure.code === "json_parse_failed" && !rawParse
                      ? "No parse error recorded for this stage"
                      : rawParse || "n/a";
                  const compressedThemes = det!.compressedThemeCount ?? 0;
                  const finalMaterial = det!.finalPromptMaterialCount ?? 0;
                  const rows: [string, string][] = [
                    ["Provider", det!.provider || "Ollama"],
                    ["Model", det!.modelName || "unknown"],
                    ["Activities", `${det!.activityCount}`],
                    ["Sources (inventory)", `${det!.repoCount ?? "n/a"}`],
                    ["Selected commits", `${det!.selectedCommits ?? "n/a"}`],
                    ["Compressed themes", compressedThemes ? `${compressedThemes}` : "n/a"],
                    ["Final prompt material count", finalMaterial ? `${finalMaterial}` : "n/a"],
                    ...promptRows,
                    ["Duration", `${det!.durationMs} ms`],
                    ["Failure", det!.errorType || generationFailure.code],
                    ["Parse error", parseErrLine],
                    ["Retries", `${det!.retryCount ?? 0}`],
                    ["JSON repair attempted", det!.repairAttempted ? "yes" : "no"],
                    [
                      "JSON repair succeeded",
                      det!.repairAttempted ? (det!.repairSucceeded ? "yes" : "no") : "n/a",
                    ],
                    ["Content repair attempted", det!.contentRepairAttempted ? "yes" : "no"],
                    [
                      "Content repair fields",
                      det!.contentRepairAttempted
                        ? (det!.contentRepairFields ?? []).join(", ") || "none"
                        : "n/a",
                    ],
                    ["Validation", det!.validationResult || "n/a"],
                    [
                      "Validation reasons",
                      (det!.validationReasons ?? []).join("; ") || "n/a",
                    ],
                  ];
                  if (det!.contentRepairAttempted) {
                    rows.push(
                      [
                        "Validation reasons before repair",
                        (det!.validationReasonsBeforeRepair ?? []).join("; ") || "n/a",
                      ],
                      [
                        "Validation reasons after repair",
                        (det!.validationReasonsAfterRepair ?? []).join("; ") || "none",
                      ],
                    );
                    if ((det!.optionalFieldsDropped ?? []).length > 0) {
                      rows.push([
                        "Optional fields dropped",
                        (det!.optionalFieldsDropped ?? []).join(", "),
                      ]);
                    }
                    if ((det!.deterministicFieldsAdjusted ?? []).length > 0) {
                      rows.push([
                        "Deterministic fields adjusted",
                        (det!.deterministicFieldsAdjusted ?? []).join(", "),
                      ]);
                    }
                    if ((det!.validationWarnings ?? []).length > 0) {
                      rows.push(["Validation warnings", (det!.validationWarnings ?? []).join("; ")]);
                    }
                    if (det!.contentRepairSucceeded) {
                      rows.push(["Content repair succeeded", det!.contentRepairSucceeded]);
                    }
                  }
                  if (parseDiag) {
                    rows.push(
                      ["Raw model output (preview)", parseDiag.rawModelOutputPreview || "n/a"],
                      ["Extracted JSON (preview)", parseDiag.extractedJsonPreview || "n/a"],
                      ["Detected thinking block", parseDiag.detectedThinkingBlock || "n/a"],
                      ["Detected markdown fence", parseDiag.detectedMarkdownFence || "n/a"],
                      ["Detected JSON candidate", parseDiag.detectedJsonCandidate || "n/a"],
                    );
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

  const archivePlacing = useMemo(
    () => (active ? archiveChapterPlacing(chapterSummaries, active.id) : null),
    [active?.id, chapterSummaries],
  );

  return (
    <AppShell>
      <AnimatePresence>
        {sourceActionToast ? (
          <motion.div
            key="source-action-toast"
            role="status"
            aria-live="polite"
            initial={{ opacity: 0, y: -10 }}
            animate={{ opacity: 1, y: 0 }}
            exit={{ opacity: 0, y: -8 }}
            transition={{ duration: 0.2, ease: "easeOut" }}
            className="pointer-events-none fixed left-1/2 top-4 z-[260] max-w-[min(calc(100vw-2rem),24rem)] -translate-x-1/2 rounded-xl border border-parchment-200/70 bg-parchment-100/95 px-4 py-2.5 text-center text-xs font-medium leading-snug text-ink-700 shadow-[0_1px_0_rgba(255,255,255,.5)_inset,0_8px_24px_-10px_rgba(31,26,20,.18)]"
          >
            {sourceActionToast}
          </motion.div>
        ) : null}
      </AnimatePresence>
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
                className={`grid items-start gap-x-8 gap-y-0 xl:gap-x-10 ${focusMode ? "xl:grid-cols-1" : "xl:grid-cols-[minmax(0,1fr)_min(228px,20vw)]"}`}
              >
                <div
                  className={`min-w-0 w-full max-w-4xl xl:col-start-1 xl:row-start-1 ${
                    focusMode ? "mx-auto" : "ml-0 mr-auto"
                  }`}
                >
                  <KathaHeader
                    version={appSemVer}
                    trailing={
                      !showSetupScreen ? (
                        <div className="flex items-center gap-1">
                          <button
                            type="button"
                            aria-label="Open settings"
                            title="Settings"
                            onClick={() => {
                              void refreshActiveSourceFromBackend();
                              setSettingsInitialTab("sources");
                              setSettingsOpen(true);
                            }}
                            className="inline-flex h-8 w-8 shrink-0 items-center justify-center rounded-full border-0 bg-transparent text-stone-400 shadow-none transition-colors duration-150 hover:bg-stone-200/35 hover:text-stone-700 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-stone-300/80"
                          >
                            <Settings className="h-4 w-4" strokeWidth={1.65} aria-hidden />
                          </button>
                          {active ? (
                            <button
                              type="button"
                              aria-label={focusMode ? "Exit focus mode" : "Focus mode"}
                              title={focusMode ? "Exit focus mode" : "Focus mode"}
                              aria-pressed={focusMode}
                              onClick={() => setFocusMode((v) => !v)}
                              className={`inline-flex h-8 w-8 shrink-0 items-center justify-center rounded-full border-0 bg-transparent shadow-none transition-colors duration-150 hover:bg-stone-200/35 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-stone-300/80 ${
                                focusMode ? "text-stone-700 ring-1 ring-stone-300/60" : "text-stone-400 hover:text-stone-700"
                              }`}
                            >
                              <Focus className="h-4 w-4" strokeWidth={1.65} aria-hidden />
                            </button>
                          ) : null}
                        </div>
                      ) : null
                    }
                  />
                </div>

                <div
                  className={`min-w-0 w-full max-w-4xl xl:col-start-1 xl:row-start-2 ${
                    focusMode ? "mx-auto" : "ml-0 mr-auto"
                  }`}
                >
                  {storyAlerts}
                  {loading && active ? (
                    <GenerationLoadingCard
                      progress={genProgress ?? INITIAL_GENERATION_PROGRESS}
                      indeterminate={genIndeterminate}
                      preset={preset}
                      customFrom={customFrom}
                      customTo={customTo}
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
                          onOpenSetup={() => void openLocalWriterSettings()}
                          onOpenPastChapters={() => setPastDrawerOpen(true)}
                          showPastChaptersLink={chapterSummaries.length > 0}
                          localWriterStatus={localWriterStatus}
                          onRetryLocalWriter={() => void runReadinessProbe()}
                          generationIndeterminate={genIndeterminate}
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
                        <div
                          ref={chapterTopRef}
                          className={`min-w-0 w-full px-4 sm:px-5 ${focusMode ? "mx-auto" : "ml-0 mr-auto"}`}
                        >
                          <ChapterPageTransition
                            chapterId={active.id}
                            direction={chapterPageDirection}
                          >
                            <ChapterHero
                              entry={active}
                              revealStage={revealStage}
                              focusMode={focusMode}
                              archivePlacing={archivePlacing}
                            />
                            <StorySections
                              entry={active}
                              revealStage={revealStage}
                              focusMode={focusMode}
                            />
                          </ChapterPageTransition>
                        </div>
                      </ChapterRenderBoundary>
                      <div className={`min-w-0 w-full px-4 sm:px-5 ${focusMode ? "mx-auto" : "ml-0 mr-auto"}`}>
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
                          onOpenSetup={() => void openLocalWriterSettings()}
                          onOpenPastChapters={() => setPastDrawerOpen(true)}
                          showPastChaptersLink={!focusMode && !isXlViewport}
                          localWriterStatus={localWriterStatus}
                          onRetryLocalWriter={() => void runReadinessProbe()}
                          generationIndeterminate={genIndeterminate}
                        />
                      </div>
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

      <WriteNextChapterSticky
        show={Boolean(active) && !loading && !showSetupScreen}
        sectionRef={continueSectionRef}
        observeKey={active?.id}
      />

      <SettingsDrawer
        open={settingsOpen}
        onClose={() => setSettingsOpen(false)}
        initialTab={settingsInitialTab}
        activeSourceProvider={activeSourceProvider}
        onActiveSourceChange={(p) => void handleActiveSourceChange(p)}
        setupStatus={setupStatus}
        tokenInput={settingsSourceToken}
        onTokenInput={setSettingsSourceToken}
        onVerifyGitHub={(t) => void verifyGitHub(t)}
        onOpenGitHubTokenSettings={() => void OpenGitHubTokenSettings()}
        onRemoveGitHubToken={() => void removeGitHubToken()}
        onRemoveGitLabToken={() => void removeGitLabToken()}
        onVerifyGitLab={(args) => void verifyGitLab(args)}
        githubVerification={githubVerification}
        githubVerifying={githubVerifying}
        gitlabVerification={gitlabVerification}
        gitlabVerifying={gitlabVerifying}
        localAIDiagnostics={localAIDiagnostics}
        localWriterMeta={localWriterMeta}
        onApplyWriterModel={applyWriterModelFromSettings}
        writerModelApplyError={writerModelApplyError}
        onClearWriterModelApplyError={() => setWriterModelApplyError("")}
        activeChapterId={active?.id ?? null}
        onSelectArchiveChapter={(id) => void handleSelectArchiveChapter(id)}
        onArchiveChanged={() => void handleArchiveChanged()}
      />
    </AppShell>
  );
}

export default App;
