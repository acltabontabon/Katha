import { motion } from "framer-motion";
import { AnimatePresence } from "../ui/AnimatePresence";
import { Check, ChevronDown, ChevronRight, Loader2 } from "lucide-react";
import { useEffect, useState } from "react";
import { GetLocalDataPath, SetOllamaHost } from "../../../wailsjs/go/main/App";
import { useSourceProvider } from "../../hooks/useSourceProvider";
import type { LocalAIDiagnostics, SetupStatus } from "../../types";
import { SetupActionPanel } from "./SetupActionPanel";

const MODEL_LABEL = "qwen3:8b";

const PIPELINE_STEPS: { id: string; label: string }[] = [
  { id: "Checking Ollama", label: "Checking Ollama" },
  { id: "Installing Ollama", label: "Installing Ollama" },
  { id: "Starting Ollama", label: "Starting Ollama" },
  { id: "Downloading model", label: `Downloading model (${MODEL_LABEL})` },
  { id: "Loading model", label: "Loading model" },
  { id: "Running test", label: "Running test" },
];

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

function stepIndex(currentStep: string): number {
  const legacy: Record<string, number> = {
    "Checking local AI": 0,
    "Installing Ollama if needed": 1,
    "Testing story generation": 5,
  };
  if (currentStep in legacy) {
    return legacy[currentStep]!;
  }
  const i = PIPELINE_STEPS.findIndex((s) => s.id === currentStep);
  if (i >= 0) return i;
  if (currentStep === "Completed" || currentStep === "Ready to write your Katha") return PIPELINE_STEPS.length;
  return 0;
}

function diagRow(label: string, value: string): JSX.Element {
  return (
    <div className="grid grid-cols-[minmax(0,1fr)_minmax(0,1.2fr)] gap-x-2 gap-y-0.5 border-b border-parchment-200/60 py-1 last:border-b-0">
      <span className="font-medium text-ink-600">{label}</span>
      <span className="break-all font-mono text-[10px] text-ink-700">{value || "—"}</span>
    </div>
  );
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
  const [showDiag, setShowDiag] = useState(false);
  const [showAdvanced, setShowAdvanced] = useState(false);
  const [hostDraft, setHostDraft] = useState(savedOllamaHost);
  const [hostSaving, setHostSaving] = useState(false);
  const [hostMessage, setHostMessage] = useState("");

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

  const currentStep = status?.currentStep ?? "";
  const curIdx = stepIndex(currentStep);
  const allPipelineDone =
    !!status?.localAIReady ||
    currentStep === "Completed" ||
    currentStep === "Ready to write your Katha";
  const stalled = inProgress && elapsedMs > 90_000;
  const downloadTotal = status?.downloadTotal ?? 0;
  const downloadDone = status?.downloadCompleted ?? 0;
  const hasKnownDownloadSize = downloadTotal > 0;
  const downloadPct = hasKnownDownloadSize
    ? Math.min(100, Math.max(0, Math.round((downloadDone * 100) / downloadTotal)))
    : null;
  const onDownloadStep = currentStep === "Downloading model" && inProgress;

  const onSaveHost = async () => {
    setHostMessage("");
    setHostSaving(true);
    try {
      const trimmed = hostDraft.trim();
      await SetOllamaHost(trimmed);
      onOllamaHostSaved?.(trimmed);
      setHostMessage("Saved. Katha will use this URL for the Ollama API.");
      await onCheckAgain();
    } catch (e) {
      setHostMessage(`${e}`);
    } finally {
      setHostSaving(false);
    }
  };

  const d = diagnostics;
  const modelsPreview =
    d?.installedModels?.length && d.installedModels.length > 12
      ? `${d.installedModels.slice(0, 12).join(", ")}… (${d.installedModels.length} total)`
      : (d?.installedModels ?? []).join(", ");

  return (
    <div className="flex h-full min-h-0 max-h-full flex-col">
      <h1 className="shrink-0 font-serif text-2xl font-semibold tracking-tight text-ink-900 sm:text-[1.65rem]">
        Prepare your local writer
      </h1>

      <ol className="mt-3 min-h-0 max-h-[min(280px,38vh)] flex-1 space-y-1 overflow-y-auto overscroll-contain border-l border-parchment-200/90 pl-3 sm:max-h-[min(300px,40vh)]">
        {PIPELINE_STEPS.map((step, i) => {
          const isDone = allPipelineDone || i < curIdx;
          const isActive =
            inProgress && i === curIdx && curIdx < PIPELINE_STEPS.length && !status?.errorMessage;

          return (
            <motion.li
              key={step.id}
              layout
              initial={false}
              animate={{ opacity: 1, x: 0 }}
              transition={{ duration: 0.18 }}
              className="relative py-0.5 pl-5"
            >
              <span className="absolute left-0 top-1.5 flex h-4 w-4 items-center justify-center rounded-full border border-parchment-200 bg-parchment-50">
                {isDone ? (
                  <Check className="h-2.5 w-2.5 text-emerald-600" aria-hidden />
                ) : isActive ? (
                  <Loader2 className="h-2.5 w-2.5 animate-spin text-accent-600" aria-hidden />
                ) : (
                  <span className="h-1.5 w-1.5 rounded-full bg-parchment-300" />
                )}
              </span>
              <p
                className={`text-xs font-medium leading-snug ${
                  isActive ? "text-accent-700" : isDone ? "text-ink-800" : "text-ink-500"
                }`}
              >
                {step.label}
              </p>
            </motion.li>
          );
        })}
      </ol>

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
            Still working — large downloads can take several minutes. Keep this window open.
          </p>
        ) : null}
      </div>

      <div className="mt-3 shrink-0">
        <SetupActionPanel
          primaryLabel={inProgress ? "Setting up local writer…" : "Set up local AI"}
          primaryAction={onSetup}
          primaryDisabled={inProgress}
          primaryLoading={inProgress}
          secondaryLabel={checkBusy ? "Checking…" : "Check again"}
          secondaryAction={() => void onCheckAgain()}
          secondaryDisabled={inProgress || checkBusy}
        />
      </div>

      <div className="mt-3 shrink-0 rounded-2xl border border-parchment-200/80 bg-parchment-50/80">
        <button
          type="button"
          onClick={() => setShowDiag((v) => !v)}
          className="flex w-full items-center gap-2 px-3 py-2 text-left text-xs font-semibold text-ink-700"
        >
          {showDiag ? (
            <ChevronDown className="h-4 w-4 shrink-0 text-ink-500" aria-hidden />
          ) : (
            <ChevronRight className="h-4 w-4 shrink-0 text-ink-500" aria-hidden />
          )}
          Show details
        </button>
        {showDiag && d ? (
          <div className="border-t border-parchment-200/70 px-3 py-2 text-[11px] leading-snug">
            {diagRow("apiReachable", String(d.apiReachable))}
            {diagRow("apiEndpoint", d.apiEndpoint)}
            {diagRow("apiError", d.apiError)}
            {diagRow("cliFound", String(d.cliFound))}
            {diagRow("cliPath", d.cliPath)}
            {diagRow("expectedModel", d.expectedModel)}
            {diagRow("installedModels", modelsPreview || "—")}
            {diagRow("modelAvailable", String(d.modelAvailable))}
            {diagRow("lastCheckAt", d.lastCheckAt)}
            {diagRow("platform", d.platform)}
            {diagRow("appDataPath", d.appDataPath || localDataPath)}
          </div>
        ) : showDiag ? (
          <p className="border-t border-parchment-200/70 px-3 py-2 text-[11px] text-ink-500">
            Run &quot;Check again&quot; to load diagnostics.
          </p>
        ) : null}
      </div>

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

      <div className="mt-auto shrink-0 space-y-2 pt-3 text-[11px] leading-snug text-ink-500">
        {localDataPath ? (
          <p>
            <span className="font-medium text-ink-600">Local data:</span>{" "}
            <span className="break-all font-mono text-[10px] text-ink-600">{localDataPath}</span>
          </p>
        ) : null}
        <p>Your chapters are stored locally on this device.</p>
        <p>
          Katha processes your {activityLabel} activity locally through Ollama. Your activity is not sent to external AI
          services.
        </p>
      </div>
    </div>
  );
}
