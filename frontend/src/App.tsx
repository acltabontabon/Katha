import { motion } from "framer-motion";
import { AnimatePresence } from "./components/ui/AnimatePresence";
import { useCallback, useEffect, useState } from "react";
import {
  GetSetupStatus,
  History,
  OpenOllama,
  OpenGitHubTokenSettings,
  RemoveGitHubToken,
  RunModelTest,
  RunSetup,
  SetSelectedDefaultRange,
  SkipGitHubForNow,
  VerifyGitHubToken,
  WriteKatha,
} from "../wailsjs/go/main/App";
import { AppShell } from "./components/AppShell";
import { ChapterHero } from "./components/ChapterHero";
import { EmptyStoryState } from "./components/EmptyStoryState";
import { KathaHeader } from "./components/KathaHeader";
import { KathaTimelineDrawer } from "./components/KathaTimelineDrawer";
import { LoadingStoryState } from "./components/LoadingStoryState";
import { PastChapters } from "./components/PastChapters";
import { PastChaptersDrawer } from "./components/PastChaptersDrawer";
import { StorySections } from "./components/StorySections";
import { SetupScreen } from "./components/setup/SetupScreen";
import { Toolbar } from "./components/ToolbarMotion";
import { buildKathaMarkdown } from "./lib/buildKathaMarkdown";
import { sceneTransition } from "./lib/motionPresets";
import type {
  GitHubVerificationResult,
  KathaEntry,
  MockTheme,
  RangePreset,
  SetupStatus,
} from "./types";

const DEFAULT_SETUP_MODEL = "llama3.2:3b";

function App() {
  const [preset, setPreset] = useState<RangePreset>("weekly");
  const [customFrom, setCustomFrom] = useState("");
  const [customTo, setCustomTo] = useState("");
  const [loading, setLoading] = useState(false);
  const [rawOpen, setRawOpen] = useState(false);
  const [pastDrawerOpen, setPastDrawerOpen] = useState(false);
  const [active, setActive] = useState<KathaEntry | null>(null);
  const [entries, setEntries] = useState<KathaEntry[]>([]);
  const [error, setError] = useState("");
  const [mockTheme, setMockTheme] = useState<MockTheme>("balanced");
  const [focusMode, setFocusMode] = useState(false);
  const [revealStage, setRevealStage] = useState(4);
  const [revealToken, setRevealToken] = useState(0);
  const [setupStatus, setSetupStatus] = useState<SetupStatus | null>(null);
  const [setupGateLoading, setSetupGateLoading] = useState(true);
  const [showSetupScreen, setShowSetupScreen] = useState(false);
  const [setupInProgress, setSetupInProgress] = useState(false);
  const [setupStepIndex, setSetupStepIndex] = useState(0);
  const [setupActiveMessage, setSetupActiveMessage] = useState("Looking for Ollama...");
  const [setupShowDetails, setSetupShowDetails] = useState(false);
  const [setupModelTesting, setSetupModelTesting] = useState(false);
  const [githubVerification, setGitHubVerification] =
    useState<GitHubVerificationResult | null>(null);
  const [githubVerifying, setGitHubVerifying] = useState(false);
  const [selectedDefaultRange, setSelectedDefaultRange] =
    useState<RangePreset>("weekly");

  const reloadHistory = useCallback(async () => {
    const result = await History();
    setEntries(result as KathaEntry[]);
    if (result.length > 0) {
      setActive((prev) => prev ?? (result[0] as KathaEntry));
    }
  }, []);

  useEffect(() => {
    const checkSetup = async () => {
      setSetupGateLoading(true);
      try {
        const status = (await GetSetupStatus()) as SetupStatus;
        setSetupStatus(status);
        if (status.selectedDefaultRange) {
          setSelectedDefaultRange(status.selectedDefaultRange as RangePreset);
          setPreset(status.selectedDefaultRange as RangePreset);
        }
        setShowSetupScreen(status.needsOnboarding);
        if (!status.needsOnboarding) {
          await reloadHistory();
        }
      } catch (e) {
        setError(`${e}`);
        setShowSetupScreen(true);
      } finally {
        setSetupGateLoading(false);
      }
    };
    void checkSetup();
  }, [reloadHistory]);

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
    setLoading(true);
    setError("");
    try {
      const fromISO = customFrom ? new Date(customFrom).toISOString() : "";
      const toISO = customTo ? new Date(customTo).toISOString() : "";
      const result = (await WriteKatha(
        preset,
        fromISO,
        toISO,
        mockTheme,
      )) as KathaEntry;
      setRevealStage(1);
      setRevealToken((n) => n + 1);
      setActive(result);
      await reloadHistory();
    } catch (e) {
      setError(`${e}`);
    } finally {
      setLoading(false);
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
    setSetupShowDetails(false);
    setSetupStepIndex(0);
    setSetupActiveMessage("Starting your local writer...");
    const stepMessages = [
      "Starting your local writer...",
      "Waiting for it to respond...",
      "Trying again...",
      "Still warming up...",
      "Almost ready to tell your story...",
    ];
    const ticker = window.setInterval(() => {
      setSetupStepIndex((prev) => Math.min(prev + 1, 4));
      setSetupActiveMessage((prev) => {
        const nextIndex = (stepMessages.indexOf(prev) + 1) % stepMessages.length;
        return stepMessages[nextIndex] ?? stepMessages[0];
      });
    }, 1400);
    try {
      const status = (await RunSetup(DEFAULT_SETUP_MODEL)) as SetupStatus;
      setSetupStatus(status);
      if (status.progressMessage) {
        setSetupActiveMessage(status.progressMessage);
      }
      if (!status.needsOnboarding && status.testPassed) {
        await reloadHistory();
      }
    } catch (e) {
      setSetupStatus((prev) => ({
        installed: prev?.installed ?? false,
        running: prev?.running ?? false,
        modelAvailable: prev?.modelAvailable ?? false,
        testPassed: false,
        testPreview: prev?.testPreview ?? "",
        currentStep: "Checking local AI",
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
      window.clearInterval(ticker);
      setSetupStepIndex(5);
      setSetupInProgress(false);
    }
  }, [reloadHistory]);

  const runModelTest = useCallback(async () => {
    setSetupModelTesting(true);
    setSetupActiveMessage("Testing a short Katha...");
    try {
      const status = (await RunModelTest()) as SetupStatus;
      setSetupStatus(status);
      if (status.progressMessage) {
        setSetupActiveMessage(status.progressMessage);
      }
      if (!status.needsOnboarding && status.testPassed) {
        await reloadHistory();
      }
    } catch (e) {
      setError(`${e}`);
    } finally {
      setSetupModelTesting(false);
    }
  }, [reloadHistory]);

  const verifyGitHub = useCallback(async (token: string) => {
    setGitHubVerifying(true);
    setSetupShowDetails(false);
    try {
      const result = (await VerifyGitHubToken(token)) as GitHubVerificationResult;
      setGitHubVerification(result);
      const status = (await GetSetupStatus()) as SetupStatus;
      setSetupStatus(status);
      setShowSetupScreen(status.needsOnboarding);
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
    } finally {
      setGitHubVerifying(false);
    }
  }, []);

  const skipGitHub = useCallback(async () => {
    const status = (await SkipGitHubForNow()) as SetupStatus;
    setSetupStatus(status);
    setShowSetupScreen(status.needsOnboarding);
  }, []);

  const removeGitHubToken = useCallback(async () => {
    await RemoveGitHubToken();
    setGitHubVerification(null);
    const status = (await GetSetupStatus()) as SetupStatus;
    setSetupStatus(status);
    setShowSetupScreen(true);
  }, []);

  const selectDefaultRange = useCallback(async (value: string) => {
    await SetSelectedDefaultRange(value);
    setSelectedDefaultRange(value as RangePreset);
    setPreset(value as RangePreset);
    const status = (await GetSetupStatus()) as SetupStatus;
    setSetupStatus({
      ...status,
      selectedDefaultRange: value,
      sampleActivityCount:
        githubVerification?.sampleActivityCount ?? status.sampleActivityCount,
    });
  }, [githubVerification?.sampleActivityCount]);

  const writeFirstKatha = useCallback(async () => {
    setPreset(selectedDefaultRange);
    await write();
    setShowSetupScreen(false);
  }, [selectedDefaultRange]);

  return (
    <AppShell>
      {!showSetupScreen && !setupGateLoading && (
        <>
          <KathaHeader
            onOpenPastChapters={() => setPastDrawerOpen(true)}
            hidePastChaptersButton={focusMode}
          />
          <Toolbar
            preset={preset}
            onPresetChange={setPreset}
            customFrom={customFrom}
            customTo={customTo}
            onCustomFromChange={setCustomFrom}
            onCustomToChange={setCustomTo}
            mockTheme={mockTheme}
            onMockThemeChange={setMockTheme}
            loading={loading}
            onGenerate={write}
            onRegenerate={write}
            onCopy={copyKatha}
            onExportMarkdown={exportMarkdown}
            onToggleRaw={() => setRawOpen((o) => !o)}
            rawOpen={rawOpen}
            hasActiveChapter={!!active}
            focusMode={focusMode}
            onToggleFocusMode={() => setFocusMode((v) => !v)}
            onOpenSetup={() => setShowSetupScreen(true)}
          />
        </>
      )}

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

      {setupGateLoading ? (
        <motion.div
          initial={{ opacity: 0, y: 6 }}
          animate={{ opacity: 1, y: 0 }}
          className="mx-auto max-w-2xl rounded-3xl border border-parchment-200/90 bg-parchment-50/90 p-6 text-center shadow-paper"
        >
          <p className="text-base font-medium text-ink-700">
            Checking your local writer...
          </p>
          <p className="mt-2 text-sm text-ink-500">
            Katha is making sure local AI is ready.
          </p>
        </motion.div>
      ) : (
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
                onWriteFirstKatha={() => void writeFirstKatha()}
                onOpenOllama={() => void OpenOllama()}
                onVerifyGitHub={(token) => void verifyGitHub(token)}
                onSkipGitHub={() => void skipGitHub()}
                onOpenGitHubTokenSettings={() => void OpenGitHubTokenSettings()}
                onRemoveGitHubToken={() => void removeGitHubToken()}
                selectedRange={selectedDefaultRange}
                onSelectRange={(value) => void selectDefaultRange(value)}
                githubVerification={githubVerification}
                githubVerifying={githubVerifying}
                showDetails={setupShowDetails}
                onToggleDetails={() => setSetupShowDetails((prev) => !prev)}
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
                className={`grid gap-10 xl:items-start ${focusMode ? "xl:grid-cols-1" : "xl:grid-cols-[1fr_280px]"}`}
              >
                <motion.div
                  layout
                  className={`min-w-0 ${focusMode ? "mx-auto max-w-4xl" : "max-w-3xl"}`}
                >
                  <AnimatePresence mode="wait">
                    {loading ? (
                      <motion.div key="loading" {...sceneTransition}>
                        <LoadingStoryState />
                      </motion.div>
                    ) : active ? (
                      <motion.div
                        key={`${active.id}-${preset}-${revealToken}`}
                        initial={{ opacity: 0, x: 8 }}
                        animate={{ opacity: 1, x: 0 }}
                        exit={{ opacity: 0, x: -8 }}
                        transition={{ duration: 0.28 }}
                        className="space-y-0"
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
                      </motion.div>
                    ) : (
                      <motion.div key="empty" {...sceneTransition}>
                        <EmptyStoryState onGenerate={write} />
                      </motion.div>
                    )}
                  </AnimatePresence>
                </motion.div>

                <aside className={focusMode ? "hidden" : "hidden xl:block"}>
                  <div className="sticky top-6 rounded-2xl border border-parchment-200/90 bg-parchment-50/90 p-4 shadow-paper">
                    <PastChapters
                      entries={entries}
                      active={active}
                      onSelect={(entry) => {
                        setRevealStage(4);
                        setActive(entry);
                      }}
                    />
                  </div>
                </aside>
              </div>
            </motion.div>
          )}
        </AnimatePresence>
      )}

      <PastChaptersDrawer
        open={!focusMode && pastDrawerOpen}
        onClose={() => setPastDrawerOpen(false)}
        entries={entries}
        active={active}
        onSelect={(entry) => {
          setRevealStage(4);
          setActive(entry);
        }}
      />

      <KathaTimelineDrawer
        open={rawOpen}
        onClose={() => setRawOpen(false)}
        entry={active}
      />
    </AppShell>
  );
}

export default App;
