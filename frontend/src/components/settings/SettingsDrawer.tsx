import { motion } from "framer-motion";
import { X } from "lucide-react";
import { useCallback, useEffect, useId, useState } from "react";
import { AnimatePresence } from "../ui/AnimatePresence";
import { ConnectSourcePanel } from "../setup/ConnectSourcePanel";
import { SettingsArchivePanel } from "./SettingsArchivePanel";
import type { LocalWriterStatus } from "../../lib/localWriterStatus";
import type {
  GitHubVerificationResult,
  GitLabVerificationResult,
  LocalAIDiagnostics,
  SetupStatus,
} from "../../types";

export type SettingsTab = "sources" | "local" | "archive";

type Props = {
  open: boolean;
  onClose: () => void;
  initialTab: SettingsTab;
  /** Current activity source when both GitHub and GitLab are connected */
  activeSourceProvider: string;
  onActiveSourceChange: (provider: "github" | "gitlab") => void;
  setupStatus: SetupStatus | null;
  tokenInput: string;
  onTokenInput: (v: string) => void;
  onVerifyGitHub: (token: string) => void;
  onOpenGitHubTokenSettings: () => void;
  onRemoveGitHubToken: () => void;
  onRemoveGitLabToken: () => void;
  onVerifyGitLab: (args: {
    host: string;
    token: string;
    scope: string;
    groupPath: string;
    projectPaths: string;
    includeArchived: boolean;
    includeMergeRequests: boolean;
    includeIssues: boolean;
    commitEmailAliases: string;
  }) => void;
  githubVerification: GitHubVerificationResult | null;
  githubVerifying: boolean;
  gitlabVerification: GitLabVerificationResult | null;
  gitlabVerifying: boolean;
  localWriterStatus: LocalWriterStatus;
  localAIDiagnostics: LocalAIDiagnostics | null;
  localWriterMeta: { modelName: string; endpoint: string; lastCheckedAt: string | null } | null;
  onRecheckLocalWriter: () => void;
  setupProbeBusy: boolean;
  onRunModelTest: () => void;
  setupModelTesting: boolean;
  onApplyWriterModel: (model: string) => Promise<void>;
  writerModelApplyError: string;
  onClearWriterModelApplyError: () => void;
  activeChapterId: string | null;
  onSelectArchiveChapter: (id: string) => void;
  onArchiveChanged: () => void | Promise<void>;
};

const tabBtn =
  "rounded-xl px-3 py-2 text-sm font-medium transition-colors focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-stone-300/70";

export function SettingsDrawer({
  open,
  onClose,
  initialTab,
  activeSourceProvider,
  onActiveSourceChange,
  setupStatus,
  tokenInput,
  onTokenInput,
  onVerifyGitHub,
  onOpenGitHubTokenSettings,
  onRemoveGitHubToken,
  onRemoveGitLabToken,
  onVerifyGitLab,
  githubVerification,
  githubVerifying,
  gitlabVerification,
  gitlabVerifying,
  localWriterStatus,
  localAIDiagnostics,
  localWriterMeta,
  onRecheckLocalWriter,
  setupProbeBusy,
  onRunModelTest,
  setupModelTesting,
  onApplyWriterModel,
  writerModelApplyError,
  onClearWriterModelApplyError,
  activeChapterId,
  onSelectArchiveChapter,
  onArchiveChanged,
}: Props) {
  const panelId = useId();
  const [tab, setTab] = useState<SettingsTab>(initialTab);
  const [showTokenHint, setShowTokenHint] = useState(false);
  const [showHelpModal, setShowHelpModal] = useState(false);
  const [modelDraft, setModelDraft] = useState("");
  const [applyBusy, setApplyBusy] = useState(false);

  useEffect(() => {
    if (!open) return;
    setTab(initialTab);
  }, [open, initialTab]);

  useEffect(() => {
    const m = (localWriterMeta?.modelName ?? "").trim();
    if (m) setModelDraft(m);
  }, [open, localWriterMeta?.modelName]);

  useEffect(() => {
    if (!open) return;
    const onKey = (e: KeyboardEvent) => {
      if (e.key === "Escape") onClose();
    };
    document.addEventListener("keydown", onKey);
    return () => document.removeEventListener("keydown", onKey);
  }, [open, onClose]);

  const installedModels = localAIDiagnostics?.installedModels ?? [];
  const draftInList = installedModels.some((m) => m === modelDraft);
  const apiReachable = Boolean(localAIDiagnostics?.apiReachable);
  const bothSources =
    Boolean(setupStatus?.githubConnected) && Boolean(setupStatus?.gitlabConnected);
  const activeNorm = (activeSourceProvider || "").trim().toLowerCase();

  const handleApplyModel = useCallback(async () => {
    const m = modelDraft.trim();
    if (!m) return;
    setApplyBusy(true);
    onClearWriterModelApplyError();
    try {
      await onApplyWriterModel(m);
    } finally {
      setApplyBusy(false);
    }
  }, [modelDraft, onApplyWriterModel, onClearWriterModelApplyError]);

  return (
    <AnimatePresence>
      {open ? (
        <>
          <motion.button
            type="button"
            aria-label="Close settings"
            className="fixed inset-0 z-[200] bg-ink-900/45 backdrop-blur-[3px]"
            initial={{ opacity: 0 }}
            animate={{ opacity: 1 }}
            exit={{ opacity: 0 }}
            transition={{ duration: 0.2 }}
            onClick={onClose}
          />
          <motion.div
            id={panelId}
            role="dialog"
            aria-modal="true"
            aria-labelledby="settings-drawer-title"
            className="fixed right-0 top-0 z-[210] flex h-full w-full max-w-lg flex-col border-l border-parchment-200 bg-parchment-50 shadow-[-12px_0_48px_-16px_rgba(31,26,20,0.22)]"
            initial={{ x: "100%" }}
            animate={{ x: 0 }}
            exit={{ x: "100%" }}
            transition={{ type: "spring", stiffness: 380, damping: 36 }}
          >
            <div className="flex shrink-0 items-center justify-between gap-3 border-b border-parchment-200 bg-parchment-50 px-4 py-3">
              <h2 id="settings-drawer-title" className="font-serif text-lg font-semibold text-ink-900">
                Settings
              </h2>
              <button
                type="button"
                aria-label="Close"
                className="inline-flex h-9 w-9 items-center justify-center rounded-full border border-parchment-200 bg-white text-ink-500 hover:bg-parchment-100"
                onClick={onClose}
              >
                <X className="h-4 w-4" strokeWidth={1.75} />
              </button>
            </div>

            <div className="flex shrink-0 gap-1 border-b border-parchment-200 bg-parchment-100 px-3 py-2">
              <button
                type="button"
                className={`${tabBtn} ${tab === "sources" ? "bg-white text-ink-900 shadow-sm ring-1 ring-parchment-200/60" : "text-ink-500 hover:text-ink-800 hover:bg-white/70"}`}
                onClick={() => setTab("sources")}
              >
                Sources
              </button>
              <button
                type="button"
                className={`${tabBtn} ${tab === "local" ? "bg-white text-ink-900 shadow-sm ring-1 ring-parchment-200/60" : "text-ink-500 hover:text-ink-800 hover:bg-white/70"}`}
                onClick={() => setTab("local")}
              >
                Local writer
              </button>
              <button
                type="button"
                className={`${tabBtn} ${tab === "archive" ? "bg-white text-ink-900 shadow-sm ring-1 ring-parchment-200/60" : "text-ink-500 hover:text-ink-800 hover:bg-white/70"}`}
                onClick={() => setTab("archive")}
              >
                Archive
              </button>
            </div>

            <div
              className={`min-h-0 flex-1 px-4 py-4 ${
                tab === "archive" ? "flex flex-col overflow-hidden" : "overflow-y-auto"
              }`}
            >
              {tab === "archive" ? (
                <SettingsArchivePanel
                  visible={open && tab === "archive"}
                  activeChapterId={activeChapterId}
                  onSelectChapter={(id) => onSelectArchiveChapter(id)}
                  onArchiveChanged={onArchiveChanged}
                />
              ) : tab === "sources" ? (
                <div className="space-y-6">
                  {bothSources ? (
                    <div className="rounded-2xl border border-parchment-200 bg-white px-4 py-3 text-sm text-ink-700 shadow-sm">
                      <p className="font-medium text-ink-900">Use for activity</p>
                      <p className="mt-1 text-xs text-ink-500">
                        Katha reads from one source per generation. Switch when both are connected.
                      </p>
                      <div className="mt-3 flex flex-wrap gap-4">
                        <label className="flex cursor-pointer items-center gap-2 text-sm">
                          <input
                            type="radio"
                            name="settings-active-src"
                            checked={activeNorm === "github"}
                            onChange={() => onActiveSourceChange("github")}
                            className="accent-accent-600"
                          />
                          GitHub
                        </label>
                        <label className="flex cursor-pointer items-center gap-2 text-sm">
                          <input
                            type="radio"
                            name="settings-active-src"
                            checked={activeNorm === "gitlab"}
                            onChange={() => onActiveSourceChange("gitlab")}
                            className="accent-accent-600"
                          />
                          GitLab
                        </label>
                      </div>
                    </div>
                  ) : null}

                  <ConnectSourcePanel
                    status={setupStatus}
                    tokenInput={tokenInput}
                    onTokenInput={onTokenInput}
                    onVerifyGitHub={onVerifyGitHub}
                    githubVerification={githubVerification}
                    githubVerifying={githubVerifying}
                    gitlabVerification={gitlabVerification}
                    gitlabVerifying={gitlabVerifying}
                    onVerifyGitLab={onVerifyGitLab}
                    showTokenHint={showTokenHint}
                    onShowTokenHint={() => setShowTokenHint(true)}
                    onOpenHelpModal={() => setShowHelpModal(true)}
                  />

                  <div className="flex flex-wrap gap-x-4 gap-y-2 border-t border-parchment-200 pt-4">
                    {setupStatus?.githubConnected ? (
                      <button
                        type="button"
                        onClick={() => void onRemoveGitHubToken()}
                        className="text-xs font-medium text-rose-700 underline-offset-2 hover:underline"
                      >
                        Remove GitHub token
                      </button>
                    ) : null}
                    {setupStatus?.gitlabConnected ? (
                      <button
                        type="button"
                        onClick={() => void onRemoveGitLabToken()}
                        className="text-xs font-medium text-rose-700 underline-offset-2 hover:underline"
                      >
                        Remove GitLab token
                      </button>
                    ) : null}
                  </div>

                  <p className="text-xs text-ink-500">
                    GitHub PAT:{" "}
                    <button
                      type="button"
                      className="font-medium text-accent-700 underline-offset-2 hover:underline"
                      onClick={() => void onOpenGitHubTokenSettings()}
                    >
                      Open token page
                    </button>
                  </p>
                </div>
              ) : tab === "local" ? (
                <div className="space-y-5 text-sm text-ink-700">
                  <div className="rounded-2xl border border-parchment-200 bg-white px-4 py-3 shadow-sm">
                    <p className="font-medium text-ink-900">Status</p>
                    <p className="mt-1 text-xs capitalize text-ink-600">
                      {localWriterStatus.replace(/_/g, " ")}
                      {localWriterMeta?.endpoint ? (
                        <span className="text-ink-400">
                          {" "}
                          · {localWriterMeta.endpoint.replace(/^https?:\/\//, "").replace(/\/$/, "")}
                        </span>
                      ) : null}
                    </p>
                    <div className="mt-3 flex flex-wrap gap-2">
                      <button
                        type="button"
                        disabled={setupProbeBusy}
                        onClick={() => void onRecheckLocalWriter()}
                        className="rounded-xl bg-accent-600 px-3 py-1.5 text-xs font-semibold text-white disabled:opacity-50"
                      >
                        {setupProbeBusy ? "Checking…" : "Retry check"}
                      </button>
                      <button
                        type="button"
                        disabled={setupModelTesting}
                        onClick={() => void onRunModelTest()}
                        className="rounded-xl border border-parchment-300 bg-white px-3 py-1.5 text-xs font-semibold text-ink-800 disabled:opacity-50"
                      >
                        {setupModelTesting ? "Testing…" : "Run model test"}
                      </button>
                    </div>
                  </div>

                  <div className="rounded-2xl border border-parchment-200 bg-white px-4 py-3 shadow-sm">
                    <p className="font-medium text-ink-900">Model</p>
                    <p className="mt-1 text-xs text-ink-500">
                      Choose from models Ollama reports as installed.
                    </p>
                    <label className="mt-3 block text-xs font-medium text-ink-600" htmlFor="settings-model-select">
                      Installed models
                    </label>
                    <select
                      id="settings-model-select"
                      className="mt-1 w-full rounded-2xl border border-parchment-200 bg-white px-3 py-2 text-sm text-ink-800 focus:border-accent-400 focus:outline-none disabled:opacity-60"
                      disabled={!apiReachable || (installedModels.length === 0 && !modelDraft.trim())}
                      value={draftInList || modelDraft.trim() === "" ? modelDraft : modelDraft.trim()}
                      onChange={(e) => setModelDraft(e.target.value)}
                    >
                      <option value="">
                        {!apiReachable
                          ? "Connect to Ollama first (Retry check)"
                          : installedModels.length === 0 && !modelDraft.trim()
                            ? "No models listed"
                            : "Select…"}
                      </option>
                      {!draftInList && modelDraft.trim() ? (
                        <option value={modelDraft.trim()}>{modelDraft.trim()} (current)</option>
                      ) : null}
                      {installedModels.map((m) => (
                        <option key={m} value={m}>
                          {m}
                        </option>
                      ))}
                    </select>
                    {installedModels.length > 0 && !draftInList && modelDraft.trim() ? (
                      <p className="mt-2 text-xs text-amber-800">
                        Current saved model is not in Ollama&apos;s tag list yet. Run{" "}
                        <span className="font-medium">Retry check</span> after pulling the model, or pick a listed
                        model.
                      </p>
                    ) : null}
                    <div className="mt-3 flex flex-wrap items-center gap-2">
                      <button
                        type="button"
                        disabled={applyBusy || !modelDraft.trim()}
                        onClick={() => void handleApplyModel()}
                        className="rounded-xl bg-accent-600 px-3 py-1.5 text-xs font-semibold text-white disabled:opacity-50"
                      >
                        {applyBusy ? "Saving…" : "Apply model"}
                      </button>
                    </div>
                    {writerModelApplyError ? (
                      <p className="mt-2 text-xs text-rose-700" role="alert">
                        {writerModelApplyError}
                      </p>
                    ) : null}
                  </div>
                </div>
              ) : null}
            </div>
          </motion.div>

          {showHelpModal ? (
            <div
              className="fixed inset-0 z-[220] flex items-center justify-center bg-ink-900/50 p-4"
              role="presentation"
              onClick={() => setShowHelpModal(false)}
            >
              <div
                role="dialog"
                className="max-h-[min(80vh,28rem)] w-full max-w-md overflow-y-auto rounded-2xl border border-parchment-200 bg-white p-5 text-sm text-ink-700 shadow-xl"
                onClick={(e) => e.stopPropagation()}
              >
                <p className="font-semibold text-ink-900">Token help</p>
                <ul className="mt-3 list-disc space-y-2 pl-5 text-xs leading-relaxed">
                  <li>GitHub: create a fine-grained or classic PAT with read access to your activity.</li>
                  <li>GitLab: User Settings → Access tokens; scope for read_api as needed for your host.</li>
                </ul>
                <button
                  type="button"
                  className="mt-4 rounded-xl bg-parchment-200/80 px-3 py-1.5 text-xs font-semibold text-ink-800"
                  onClick={() => setShowHelpModal(false)}
                >
                  Close
                </button>
              </div>
            </div>
          ) : null}
        </>
      ) : null}
    </AnimatePresence>
  );
}
