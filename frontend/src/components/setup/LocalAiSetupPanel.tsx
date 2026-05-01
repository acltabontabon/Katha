import { motion } from "framer-motion";
import { AnimatePresence } from "../ui/AnimatePresence";
import { Check, ChevronDown, ChevronRight, Loader2 } from "lucide-react";
import { useEffect, useMemo, useState } from "react";
import { GetLocalDataPath, SetOllamaHost } from "../../../wailsjs/go/main/App";
import { useSourceProvider } from "../../hooks/useSourceProvider";
import {
  parseLocalWriterStatus,
  type LocalWriterStatus,
} from "../../lib/localWriterStatus";
import type { LocalAIDiagnostics, SetupStatus } from "../../types";
import { SetupActionPanel } from "./SetupActionPanel";

const OLLAMA_DOWNLOAD_MAC = "https://ollama.com/download/mac";

const SETUP_TASK_LABELS = [
  "Checking local setup",
  "Preparing the writing space",
  "Downloading the language pack",
  "Warming up the local engine",
  "Testing the first sentence",
] as const;

/** Download → load → test: hide auxiliary controls; show task list only. */
function isDownloadProgressPhase(step: string): boolean {
  return (
    step === "Downloading model" || step === "Loading model" || step === "Running test"
  );
}

function computeSetupTaskStates(currentStep: string): ("complete" | "active" | "pending")[] {
  const states: ("complete" | "active" | "pending")[] = [
    "pending",
    "pending",
    "pending",
    "pending",
    "pending",
  ];
  switch (currentStep) {
    case "Checking Ollama":
      states[0] = "active";
      break;
    case "Installing Ollama":
    case "Starting Ollama":
      states[0] = "complete";
      states[1] = "active";
      break;
    case "Downloading model":
      states[0] = "complete";
      states[1] = "complete";
      states[2] = "active";
      break;
    case "Loading model":
      states[0] = "complete";
      states[1] = "complete";
      states[2] = "complete";
      states[3] = "active";
      break;
    case "Running test":
      states[0] = "complete";
      states[1] = "complete";
      states[2] = "complete";
      states[3] = "complete";
      states[4] = "active";
      break;
    default:
      states[0] = "active";
  }
  return states;
}

function formatBytes(n: number): string {
  if (!Number.isFinite(n) || n <= 0) return "0 B";
  const units = ["B", "KB", "MB", "GB", "TB"];
  let v = n;
  let u = 0;
  while (v >= 1024 && u < units.length - 1) {
    v /= 1024;
    u++;
  }
  return `${u === 0 ? Math.round(v) : v.toFixed(u >= 3 ? 2 : 1)} ${units[u]}`;
}

function statusFromDiagnostics(d: LocalAIDiagnostics | null): LocalWriterStatus {
  if (!d) return "checking";
  const r = String(d.readiness ?? "").trim();
  if (r) return parseLocalWriterStatus(r);
  if (d.apiReachable && d.modelAvailable && !d.cliFound) return "server_running_cli_missing";
  if (d.apiReachable && d.modelAvailable) return "ready";
  if (d.apiReachable && !d.modelAvailable) return "model_missing";
  if (d.canInstall) return "not_installed";
  if (d.canStart) return "not_running";
  if (!d.apiReachable) return "endpoint_unreachable";
  return "error";
}

type SetupProgressPhase =
  | "checking"
  | "installing"
  | "starting"
  | "downloading"
  | "loading"
  | "testing";

function setupPhaseFromCurrentStep(step: string): SetupProgressPhase | null {
  switch (step) {
    case "Checking Ollama":
      return "checking";
    case "Installing Ollama":
      return "installing";
    case "Starting Ollama":
      return "starting";
    case "Downloading model":
      return "downloading";
    case "Loading model":
      return "loading";
    case "Running test":
      return "testing";
    default:
      return null;
  }
}

function inProgressDisplayCopy(phase: SetupProgressPhase): { headline: string; sub: string } {
  switch (phase) {
    case "checking":
      return {
        headline: "Checking local setup",
        sub: "Katha is checking whether everything is ready on this Mac.",
      };
    case "installing":
      return {
        headline: "Looking for the writing engine",
        sub: "Katha is setting up what it needs to turn your work into chapters.",
      };
    case "starting":
      return {
        headline: "Preparing the writing space",
        sub: "Katha is getting the local service ready to respond.",
      };
    case "downloading":
      return {
        headline: "Downloading the language pack",
        sub: "This can take a little while. Katha will continue once it is ready.",
      };
    case "loading":
      return {
        headline: "Warming up the local engine",
        sub: "Katha is preparing the local setup for its first chapter.",
      };
    case "testing":
      return {
        headline: "Testing the first sentence",
        sub: "Katha is making sure the local setup can respond properly.",
      };
  }
}

function calmCopy(
  status: LocalWriterStatus,
  options: { awaitingFirstCheck: boolean },
): { headline: string; sub: string } {
  switch (status) {
    case "checking":
      if (options.awaitingFirstCheck) {
        return {
          headline: "Local setup",
          sub: "When you’re ready, check once to see if this Mac is prepared for chapters.",
        };
      }
      return {
        headline: "Checking local setup",
        sub: "Katha is checking whether everything is ready on this Mac.",
      };
    case "ready":
      return {
        headline: "Local writing is ready",
        sub: "Katha can now write chapters locally on this Mac.",
      };
    case "server_running_cli_missing":
      return {
        headline: "Local writing is ready",
        sub: "The local service is running. The command-line tool was not found, but Katha can still use it.",
      };
    case "not_installed":
      return {
        headline: "No local writing engine found",
        sub: "Set it up once, then Katha can write chapters locally.",
      };
    case "not_running":
      return {
        headline: "Local writing engine is asleep",
        sub: "Start it, then Katha can continue preparing your chapter.",
      };
    case "model_missing":
      return {
        headline: "Language pack needed",
        sub: "Download the language pack Katha uses to turn your work into chapters.",
      };
    case "endpoint_unreachable":
      return {
        headline: "Can’t reach the local service",
        sub: "Check the address under Advanced, or try again.",
      };
    case "error":
    default:
      return {
        headline: "Local setup needs attention",
        sub: "Something went wrong while preparing Katha. Try again, or run setup once more.",
      };
  }
}

type PrimaryAction = {
  label: string;
  onClick: () => void;
  disabled: boolean;
  loading: boolean;
};

function resolvePrimaryAction(args: {
  status: LocalWriterStatus;
  awaitingFirstCheck: boolean;
  checkBusy: boolean;
  inProgress: boolean;
  currentStep: string;
  onSetup: () => void;
  onCheckAgain: () => void;
  onOpenAdvanced: () => void;
}): PrimaryAction {
  const {
    status,
    awaitingFirstCheck,
    checkBusy,
    inProgress,
    onSetup,
    onCheckAgain,
    onOpenAdvanced,
  } = args;

  if (inProgress) {
    return { label: "", onClick: onSetup, disabled: true, loading: true };
  }

  switch (status) {
    case "checking":
      if (awaitingFirstCheck && !checkBusy) {
        return { label: "Check again", onClick: onCheckAgain, disabled: false, loading: false };
      }
      if (checkBusy) {
        return { label: "Checking local setup…", onClick: onCheckAgain, disabled: true, loading: true };
      }
      return { label: "Check again", onClick: onCheckAgain, disabled: false, loading: false };
    case "ready":
    case "server_running_cli_missing":
      return { label: "Continue", onClick: onCheckAgain, disabled: false, loading: false };
    case "not_installed":
      return { label: "Set up local writing", onClick: onSetup, disabled: false, loading: false };
    case "not_running":
      return { label: "Start local setup", onClick: onSetup, disabled: false, loading: false };
    case "model_missing":
      return { label: "Download language pack", onClick: onSetup, disabled: false, loading: false };
    case "endpoint_unreachable":
      return {
        label: "Review service address",
        onClick: () => {
          onOpenAdvanced();
        },
        disabled: false,
        loading: false,
      };
    case "error":
    default:
      return { label: "Try again", onClick: onCheckAgain, disabled: false, loading: false };
  }
}

type Props = {
  status: SetupStatus | null;
  inProgress: boolean;
  onSetup: () => void;
  diagnostics: LocalAIDiagnostics | null;
  onCheckAgain: () => void;
  checkBusy: boolean;
  savedOllamaHost: string;
  onOllamaHostSaved?: (host: string) => void;
};

export function LocalAiSetupPanel({
  status,
  inProgress,
  onSetup,
  diagnostics,
  onCheckAgain,
  checkBusy,
  savedOllamaHost,
  onOllamaHostSaved,
}: Props) {
  const { activityLabel } = useSourceProvider();
  const [elapsedMs, setElapsedMs] = useState(0);
  const [localDataPath, setLocalDataPath] = useState("");
  const [showAdvanced, setShowAdvanced] = useState(false);
  const [hostDraft, setHostDraft] = useState(savedOllamaHost);
  const [hostSaving, setHostSaving] = useState(false);
  const [hostMessage, setHostMessage] = useState("");

  const currentStep = status?.currentStep ?? "";

  const panelStatus = useMemo(() => {
    if (checkBusy) return "checking" as const;
    return statusFromDiagnostics(diagnostics);
  }, [checkBusy, diagnostics]);

  const awaitingFirstCheck = !diagnostics?.lastCheckAt && !checkBusy;

  const setupPhase = inProgress ? setupPhaseFromCurrentStep(currentStep) : null;

  const { headline, sub } = useMemo(() => {
    if (inProgress) {
      if (setupPhase) {
        return inProgressDisplayCopy(setupPhase);
      }
      return {
        headline: "Checking local setup",
        sub: "Katha is finishing a step in the background.",
      };
    }
    return calmCopy(panelStatus, { awaitingFirstCheck });
  }, [inProgress, setupPhase, panelStatus, awaitingFirstCheck]);

  const primary = useMemo(
    () =>
      resolvePrimaryAction({
        status: panelStatus,
        awaitingFirstCheck,
        checkBusy,
        inProgress,
        currentStep,
        onSetup,
        onCheckAgain: () => void onCheckAgain(),
        onOpenAdvanced: () => setShowAdvanced(true),
      }),
    [panelStatus, awaitingFirstCheck, checkBusy, inProgress, currentStep, onSetup, onCheckAgain],
  );

  useEffect(() => {
    void GetLocalDataPath()
      .then((p: unknown) => setLocalDataPath(typeof p === "string" ? p : ""))
      .catch(() => setLocalDataPath(""));
  }, []);

  useEffect(() => {
    setHostDraft(savedOllamaHost);
  }, [savedOllamaHost]);

  useEffect(() => {
    if (!inProgress) {
      setElapsedMs(0);
      return;
    }
    const t0 = Date.now();
    const id = window.setInterval(() => setElapsedMs(Date.now() - t0), 400);
    return () => window.clearInterval(id);
  }, [inProgress]);

  const stalled = inProgress && elapsedMs > 90_000;
  const downloadTotal = status?.downloadTotal ?? 0;
  const downloadDone = status?.downloadCompleted ?? 0;
  const hasKnownDownloadSize = downloadTotal > 0;
  const downloadPct = hasKnownDownloadSize
    ? Math.min(100, Math.max(0, Math.round((downloadDone * 100) / downloadTotal)))
    : null;
  const onDownloadStep = currentStep === "Downloading model" && inProgress;
  const suppressAuxiliaryUI = inProgress && isDownloadProgressPhase(currentStep);
  const taskRowStates = useMemo(
    () => (inProgress ? computeSetupTaskStates(currentStep) : null),
    [inProgress, currentStep],
  );

  useEffect(() => {
    if (suppressAuxiliaryUI) {
      setShowAdvanced(false);
    }
  }, [suppressAuxiliaryUI]);

  const onSaveHost = async () => {
    setHostMessage("");
    setHostSaving(true);
    try {
      const trimmed = hostDraft.trim();
      await SetOllamaHost(trimmed);
      onOllamaHostSaved?.(trimmed);
      setHostMessage("Saved. Katha will use this address for the local service.");
      await onCheckAgain();
    } catch (e) {
      setHostMessage(`${e}`);
    } finally {
      setHostSaving(false);
    }
  };

  const showStatusSpinner = inProgress || (panelStatus === "checking" && checkBusy);

  const statusDotClass = (() => {
    if (awaitingFirstCheck && panelStatus === "checking" && !checkBusy && !inProgress) {
      return "bg-parchment-400";
    }
    if (showStatusSpinner) {
      return "bg-amber-400/90";
    }
    if (panelStatus === "ready" || panelStatus === "server_running_cli_missing") {
      return "bg-emerald-600/80";
    }
    if (
      panelStatus === "not_installed" ||
      panelStatus === "not_running" ||
      panelStatus === "model_missing" ||
      panelStatus === "endpoint_unreachable"
    ) {
      return "bg-amber-600/70";
    }
    return "bg-rose-500/80";
  })();

  const showMainActionPanel = !inProgress;
  const showSecondaryInPanel =
    showMainActionPanel && !checkBusy && primary.label !== "Check again";

  return (
    <div className="flex h-full min-h-0 max-h-full flex-col">
      <h1 className="shrink-0 font-serif text-2xl font-semibold tracking-tight text-ink-900 sm:text-[1.65rem]">
        Prepare for local writing
      </h1>

      <div className="mt-4 flex shrink-0 items-start gap-3">
        <div className="mt-1.5 flex shrink-0">
          {showStatusSpinner ? (
            <Loader2 className="h-3.5 w-3.5 animate-spin text-amber-600/90" aria-hidden />
          ) : (
            <span className={`inline-block h-2 w-2 rounded-full ${statusDotClass}`} aria-hidden />
          )}
        </div>
        <div className="min-w-0 flex-1 space-y-1">
          <p className="text-sm font-medium text-ink-900">{headline}</p>
          <p className="text-sm leading-relaxed text-ink-600">{sub}</p>
        </div>
      </div>

      <div className="mt-2 shrink-0">
        <AnimatePresence>
          {onDownloadStep ? (
            <motion.div
              key="dl"
              initial={{ opacity: 0 }}
              animate={{ opacity: 1 }}
              exit={{ opacity: 0 }}
              transition={{ duration: 0.18 }}
              className="w-full min-w-0"
            >
              {hasKnownDownloadSize && downloadPct != null ? (
                <>
                  <div
                    className="relative h-2 w-full min-w-0 overflow-hidden rounded-full border border-parchment-300/80 bg-parchment-200/90 shadow-inner"
                    role="progressbar"
                    aria-valuemin={0}
                    aria-valuemax={100}
                    aria-valuenow={downloadPct}
                    aria-label={`Download progress ${downloadPct} percent`}
                  >
                    <div
                      className="h-full rounded-full bg-accent-600 transition-[width] duration-500 ease-out"
                      style={{
                        width: `${downloadPct}%`,
                        minWidth: downloadPct > 0 ? "4px" : undefined,
                      }}
                    />
                  </div>
                  <p className="mt-1 text-[11px] tabular-nums text-ink-500">
                    {downloadPct}% · {formatBytes(downloadDone)} / {formatBytes(downloadTotal)}
                  </p>
                </>
              ) : (
                <div className="relative h-2 w-full min-w-0 overflow-hidden rounded-full border border-parchment-300/80 bg-parchment-200/90 shadow-inner">
                  <motion.div
                    className="absolute inset-y-0 w-[35%] rounded-full bg-accent-500"
                    initial={false}
                    animate={{ left: ["-35%", "100%"] }}
                    transition={{ duration: 1.6, repeat: Infinity, ease: "easeInOut" }}
                  />
                </div>
              )}
            </motion.div>
          ) : null}
        </AnimatePresence>
        {stalled ? (
          <p className="mt-2 text-[11px] leading-snug text-amber-900/90">
            Large downloads can take several minutes. You can keep this window open.
          </p>
        ) : null}
      </div>

      {suppressAuxiliaryUI && taskRowStates ? (
        <div className="mt-5 shrink-0 border-t border-parchment-200/70 pt-4">
          <p className="text-[11px] font-medium tracking-wide text-ink-500">What Katha is doing</p>
          <ul className="mt-2.5 space-y-2" aria-label="Setup progress">
            {SETUP_TASK_LABELS.map((label, i) => {
              const row = taskRowStates[i] ?? "pending";
              return (
                <li key={label} className="flex items-start gap-2.5">
                  <span className="mt-0.5 flex h-4 w-4 shrink-0 items-center justify-center">
                    {row === "complete" ? (
                      <Check className="h-3 w-3 text-ink-400" strokeWidth={2.2} aria-hidden />
                    ) : row === "active" ? (
                      <Loader2 className="h-3 w-3 animate-spin text-accent-600/90" aria-hidden />
                    ) : (
                      <span className="block h-1.5 w-1.5 rounded-full bg-parchment-300" aria-hidden />
                    )}
                  </span>
                  <span
                    className={`text-[11px] leading-snug ${
                      row === "active"
                        ? "font-medium text-accent-800/95"
                        : row === "complete"
                          ? "text-ink-500"
                          : "text-ink-400/90"
                    }`}
                  >
                    {label}
                  </span>
                </li>
              );
            })}
          </ul>
        </div>
      ) : null}

      {showMainActionPanel ? (
        <div className="mt-3 shrink-0">
          <SetupActionPanel
            primaryLabel={primary.label}
            primaryAction={() => void primary.onClick()}
            primaryDisabled={primary.disabled}
            primaryLoading={primary.loading}
            secondaryLabel={showSecondaryInPanel ? "Check again" : undefined}
            secondaryAction={showSecondaryInPanel ? () => void onCheckAgain() : undefined}
            secondaryDisabled={inProgress || checkBusy}
          />
        </div>
      ) : suppressAuxiliaryUI ? null : (
        <div className="mt-3 shrink-0">
          <button
            type="button"
            onClick={() => void onCheckAgain()}
            disabled={checkBusy}
            className="text-xs font-medium text-ink-500 underline-offset-2 hover:text-ink-600 hover:underline disabled:cursor-not-allowed disabled:opacity-50"
          >
            Check again
          </button>
        </div>
      )}

      {panelStatus === "not_installed" && !inProgress ? (
        <p className="mt-2 text-xs text-ink-500">
          <a
            href={OLLAMA_DOWNLOAD_MAC}
            target="_blank"
            rel="noreferrer"
            className="font-medium text-accent-700 underline-offset-2 hover:underline"
          >
            Download the app
          </a>
          <span className="text-ink-400"> · </span>
          <span>Or use Set up local writing to install with Homebrew on this Mac.</span>
        </p>
      ) : null}

      {!suppressAuxiliaryUI ? (
        <>
          <div className="mt-2 shrink-0 rounded-2xl border border-parchment-200/60 bg-parchment-50/50">
            <button
              type="button"
              onClick={() => setShowAdvanced((v) => !v)}
              className="flex w-full items-center gap-2 px-3 py-2 text-left text-xs font-semibold text-ink-600"
            >
              {showAdvanced ? (
                <ChevronDown className="h-4 w-4 shrink-0 text-ink-500" aria-hidden />
              ) : (
                <ChevronRight className="h-4 w-4 shrink-0 text-ink-500" aria-hidden />
              )}
              Advanced: Ollama API URL
            </button>
            {showAdvanced ? (
              <div className="space-y-2 border-t border-parchment-200/60 px-3 py-2">
                <p className="text-[11px] leading-snug text-ink-500">
                  Override the default <span className="font-mono">http://127.0.0.1:11434</span>. You can also set the{" "}
                  <span className="font-mono">OLLAMA_HOST</span> environment variable when launching Katha. Leave empty to
                  use the default / env.
                </p>
                <input
                  type="url"
                  value={hostDraft}
                  onChange={(e) => setHostDraft(e.target.value)}
                  placeholder="http://127.0.0.1:11434"
                  className="w-full rounded-xl border border-parchment-300 bg-white px-3 py-2 font-mono text-[11px] text-ink-800 shadow-inner"
                />
                <div className="flex flex-wrap items-center gap-2">
                  <button
                    type="button"
                    disabled={hostSaving}
                    onClick={() => void onSaveHost()}
                    className="rounded-xl bg-accent-600 px-3 py-1.5 text-xs font-semibold text-white disabled:opacity-50"
                  >
                    {hostSaving ? "Saving…" : "Save URL"}
                  </button>
                  {hostMessage ? <span className="text-[11px] text-ink-600">{hostMessage}</span> : null}
                </div>
              </div>
            ) : null}
          </div>
        </>
      ) : null}

      <div
        className={`mt-auto shrink-0 space-y-2 text-[11px] leading-snug text-ink-500 ${
          suppressAuxiliaryUI ? "pt-14" : "pt-3"
        }`}
      >
        {suppressAuxiliaryUI ? (
          <>
            <p>Your chapters stay on this device.</p>
            <p>Katha processes your source activity locally.</p>
          </>
        ) : (
          <>
            {localDataPath ? (
              <p>
                <span className="font-medium text-ink-600">Local data:</span>{" "}
                <span className="break-all font-mono text-[10px] text-ink-600">{localDataPath}</span>
              </p>
            ) : null}
            <p>Your chapters are stored locally on this device.</p>
            <p>
              Katha processes your {activityLabel} activity on this device through your local setup. Your activity is
              not sent to external AI services.
            </p>
          </>
        )}
      </div>
    </div>
  );
}
