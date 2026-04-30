import { motion } from "framer-motion";
import { useMemo, useState } from "react";
import { Check } from "lucide-react";
import { AnimatePresence } from "../ui/AnimatePresence";
import type { GitHubVerificationResult, SetupStatus } from "../../types";
import { SetupActionPanel } from "./SetupActionPanel";
import { SetupErrorPanel } from "./SetupErrorPanel";
import { SetupIllustration } from "./SetupIllustration";
import { SetupProgress } from "./SetupProgress";
import { SetupStage } from "./SetupStage";
import { TestKathaPreview } from "./TestKathaPreview";
import {
  journeyStageLabels,
  stageFromBackendStep,
  type JourneyStage,
} from "./setupJourney";

type Props = {
  status: SetupStatus | null;
  inProgress: boolean;
  activeMessage: string;
  onSetup: () => void;
  onRetry: () => void;
  onTestAgain: () => void;
  testingModel: boolean;
  onWriteFirstKatha: () => void;
  onOpenOllama: () => void;
  onVerifyGitHub: (token: string) => void;
  onSkipGitHub: () => void;
  onOpenGitHubTokenSettings: () => void;
  onRemoveGitHubToken: () => void;
  selectedRange: string;
  onSelectRange: (value: string) => void;
  githubVerification: GitHubVerificationResult | null;
  githubVerifying: boolean;
  showDetails: boolean;
  onToggleDetails: () => void;
  welcomeDismissed: boolean;
  onDismissWelcome: () => void;
};

export function SetupWizard({
  status,
  inProgress,
  activeMessage,
  onSetup,
  onRetry,
  onTestAgain,
  testingModel,
  onWriteFirstKatha,
  onOpenOllama,
  onVerifyGitHub,
  onSkipGitHub,
  onOpenGitHubTokenSettings,
  onRemoveGitHubToken,
  selectedRange,
  onSelectRange,
  githubVerification,
  githubVerifying,
  showDetails,
  onToggleDetails,
  welcomeDismissed,
  onDismissWelcome,
}: Props) {
  const [tokenInput, setTokenInput] = useState("");
  const [showHelpModal, setShowHelpModal] = useState(false);
  const [showTokenHint, setShowTokenHint] = useState(false);

  const [rangeConfirmed, setRangeConfirmed] = useState(false);
  const activeStage = useMemo(() => {
    if (!welcomeDismissed) return "welcome" as const;
    if (!status) return "local-ai" as const;
    if (!status.localAIReady) return "local-ai" as const;
    if (!status.githubConnected) return "connect-github" as const;
    if (!rangeConfirmed && githubVerification?.connected) return "verify-github" as const;
    if (!rangeConfirmed) return "choose-range" as const;
    return "ready" as const;
  }, [status, rangeConfirmed, githubVerification?.connected, welcomeDismissed]);
  const failedStage = status?.errorMessage
    ? stageFromBackendStep(status.currentStep)
    : null;
  const isWelcomeStage = activeStage === "welcome";

  const stageNode = renderStage({
    stage: activeStage,
    status,
    inProgress,
    activeMessage,
    onSetup,
    onRetry,
    onTestAgain,
    testingModel,
    onWriteFirstKatha,
    onOpenOllama,
    tokenInput,
    onTokenInput: setTokenInput,
    onVerifyGitHub,
    onSkipGitHub,
    onOpenGitHubTokenSettings,
    onRemoveGitHubToken,
    showHelpModal,
    onOpenHelpModal: () => setShowHelpModal(true),
    onCloseHelpModal: () => setShowHelpModal(false),
    showTokenHint,
    onShowTokenHint: () => setShowTokenHint(true),
    selectedRange,
    onSelectRange: (value: string) => {
      onSelectRange(value);
      setRangeConfirmed(true);
    },
    githubVerification,
    githubVerifying,
    showDetails,
    onToggleDetails,
    onDismissWelcome,
  });

  return (
    <section className="mx-auto flex h-[calc(100vh-96px)] w-full max-w-[1140px] px-6 py-6 lg:px-8 lg:py-8">
      <div className="grid h-full w-full max-h-[calc(100vh-96px)] grid-cols-1 overflow-hidden rounded-3xl border border-parchment-200/80 bg-parchment-50/95 shadow-paper lg:grid-cols-[65%_35%]">
        <div className="flex min-h-0 flex-col">
          <div
            className={`mx-auto min-h-0 w-full max-w-[740px] flex-1 px-7 py-7 sm:px-9 sm:py-8 ${
              isWelcomeStage ? "overflow-hidden" : "overflow-auto"
            }`}
          >
            <AnimatePresence mode="wait" initial={false}>
              <div key={activeStage}>{stageNode}</div>
            </AnimatePresence>
          </div>
        </div>
        <aside className="border-t border-parchment-200/60 bg-parchment-100/35 px-6 py-6 lg:border-l lg:border-t-0">
          <div className={`space-y-4 ${isWelcomeStage ? "pt-1" : ""}`}>
            <SetupIllustration stage={activeStage} />
            <p className="text-xs font-semibold uppercase tracking-wide text-ink-500">
              Setup journey
            </p>
            <SetupProgress activeStage={activeStage} failedStage={failedStage} compact={isWelcomeStage} />
          </div>
        </aside>
      </div>
      <AnimatePresence>
        {showHelpModal ? (
          <motion.div
            className="fixed inset-0 z-50 flex items-center justify-center bg-ink-900/35 px-4"
            initial={{ opacity: 0 }}
            animate={{ opacity: 1 }}
            exit={{ opacity: 0 }}
          >
            <motion.div
              initial={{ opacity: 0, y: 10, scale: 0.98 }}
              animate={{ opacity: 1, y: 0, scale: 1 }}
              exit={{ opacity: 0, y: 6, scale: 0.98 }}
              transition={{ duration: 0.22, ease: "easeOut" }}
              className="w-full max-w-[560px] overflow-hidden rounded-3xl border border-parchment-200 bg-parchment-50 shadow-paper"
            >
              <div className="border-b border-parchment-200/80 px-5 py-4">
                <h3 className="font-serif text-2xl font-semibold text-ink-900">
                  How to create a GitHub token
                </h3>
              </div>
              <div className="max-h-[60vh] space-y-3 overflow-y-auto px-5 py-4 text-sm leading-6 text-ink-700">
                <ol className="list-inside list-decimal space-y-1">
                  <li>Go to GitHub Settings → Developer settings.</li>
                  <li>Open Personal access tokens → Fine-grained tokens.</li>
                  <li>Click "Generate new token".</li>
                  <li>Select repositories.</li>
                  <li>Under Repository permissions, set these to Read:</li>
                </ol>
                <ul className="space-y-1 pl-2">
                  {[
                    "Contents -> Read",
                    "Pull requests -> Read",
                    "Issues -> Read",
                    "Metadata -> Read",
                    "Commit statuses -> Read",
                  ].map((permission) => (
                    <li key={permission} className="flex items-center gap-2">
                      <Check className="h-4 w-4 text-emerald-600" strokeWidth={2.4} />
                      <span>{permission}</span>
                    </li>
                  ))}
                </ul>
                <p>6. Generate the token and paste it into Katha.</p>
              </div>
              <div className="flex items-center justify-between border-t border-parchment-200/80 px-5 py-4">
                <button
                  type="button"
                  onClick={onOpenGitHubTokenSettings}
                  className="text-sm font-medium text-accent-700 underline-offset-2 hover:underline"
                >
                  Open GitHub settings
                </button>
                <button
                  type="button"
                  onClick={() => setShowHelpModal(false)}
                  className="inline-flex items-center rounded-2xl border border-parchment-200 bg-parchment-50 px-4 py-2 text-sm font-medium text-ink-700"
                >
                  Close
                </button>
              </div>
            </motion.div>
          </motion.div>
        ) : null}
      </AnimatePresence>
    </section>
  );
}

function renderStage({
  stage,
  status,
  inProgress,
  activeMessage,
  onSetup,
  onRetry,
  onTestAgain,
  testingModel,
  onWriteFirstKatha,
  onOpenOllama,
  tokenInput,
  onTokenInput,
  onVerifyGitHub,
  onSkipGitHub,
  onOpenGitHubTokenSettings,
  onRemoveGitHubToken,
  showHelpModal: _showHelpModal,
  onOpenHelpModal,
  onCloseHelpModal: _onCloseHelpModal,
  showTokenHint,
  onShowTokenHint,
  selectedRange,
  onSelectRange,
  githubVerification,
  githubVerifying,
  showDetails,
  onToggleDetails,
  onDismissWelcome,
}: {
  stage: JourneyStage;
  status: SetupStatus | null;
  inProgress: boolean;
  activeMessage: string;
  onSetup: () => void;
  onRetry: () => void;
  onTestAgain: () => void;
  testingModel: boolean;
  onWriteFirstKatha: () => void;
  onOpenOllama: () => void;
  tokenInput: string;
  onTokenInput: (value: string) => void;
  onVerifyGitHub: (token: string) => void;
  onSkipGitHub: () => void;
  onOpenGitHubTokenSettings: () => void;
  onRemoveGitHubToken: () => void;
  showHelpModal: boolean;
  onOpenHelpModal: () => void;
  onCloseHelpModal: () => void;
  showTokenHint: boolean;
  onShowTokenHint: () => void;
  selectedRange: string;
  onSelectRange: (value: string) => void;
  githubVerification: GitHubVerificationResult | null;
  githubVerifying: boolean;
  showDetails: boolean;
  onToggleDetails: () => void;
  onDismissWelcome: () => void;
}) {
  if (stage === "welcome") {
    return (
      <motion.div
        initial={{ opacity: 0, scale: 0.98 }}
        animate={{ opacity: 1, scale: 1 }}
        exit={{ opacity: 0, y: -12 }}
        transition={{ duration: 0.35, ease: "easeOut" }}
        className="flex h-full items-center justify-center"
      >
        <div className="mx-auto max-w-2xl space-y-4 text-center">
          <h1 className="font-serif text-5xl font-semibold text-ink-900">Katha</h1>
          <p className="text-xl text-ink-700">Your work, told as a story.</p>
          <p className="mx-auto max-w-xl text-base leading-7 text-ink-600">
            Turn your development activity into readable chapters you can revisit, reflect on, and
            use for performance reviews.
          </p>
          <div className="pt-3">
            <button
              type="button"
              onClick={() => {
                onDismissWelcome();
                onSetup();
              }}
              className="inline-flex items-center rounded-2xl bg-accent-600 px-5 py-3 text-sm font-semibold text-white shadow-paper transition-transform duration-200 hover:-translate-y-0.5"
            >
              Start setup
            </button>
          </div>
        </div>
      </motion.div>
    );
  }

  if (status?.errorMessage) {
    return (
      <SetupStage
        title={errorTitle(stage)}
        body={status.actionableMessage || "Let's fix this step and continue your journey."}
        status={`Stage: ${journeyStageLabels[stage]}`}
      >
        <SetupErrorPanel
          title={status.errorMessage}
          suggestions={
            status.suggestedActions?.length
              ? status.suggestedActions
              : fallbackSuggestions(stage)
          }
          details={status.details}
          showDetails={showDetails}
          onToggleDetails={onToggleDetails}
        />
        <SetupActionPanel
          primaryLabel="Retry"
          primaryAction={onRetry}
          primaryDisabled={inProgress}
          secondaryLabel={status.canOpenOllama ? "Open Ollama" : undefined}
          secondaryAction={status.canOpenOllama ? onOpenOllama : undefined}
        />
      </SetupStage>
    );
  }

  switch (stage) {
    case "local-ai":
      return (
        <SetupStage
          title="Prepare your local writer"
          body="Before we open your GitHub chapter, Katha makes sure local AI is ready on this Mac."
          status={inProgress ? activeMessage : status?.progressMessage}
        >
          <TestKathaPreview preview={status?.testPreview} />
          <SetupActionPanel
            primaryLabel={inProgress ? "Preparing..." : "Set up local AI"}
            primaryAction={onSetup}
            secondaryDisabled={inProgress}
            secondaryLabel={status?.canOpenOllama ? "Open Ollama" : undefined}
            secondaryAction={status?.canOpenOllama ? onOpenOllama : undefined}
            primaryDisabled={inProgress}
          />
          <div className="mt-3">
            <button
              type="button"
              className="text-xs font-medium text-accent-700 underline-offset-2 hover:underline"
              onClick={onTestAgain}
              disabled={testingModel}
            >
              {testingModel ? "Testing..." : "Run local model test"}
            </button>
          </div>
        </SetupStage>
      );
    case "connect-github":
      return (
        <SetupStage
          title="Connect GitHub"
          body="Katha needs your GitHub activity so it can turn your work into a story."
          status="Katha uses this token only to read your GitHub activity. Your token stays on this Mac."
        >
          <label className="block text-xs font-medium uppercase tracking-wide text-ink-500">
            GitHub token
            <input
              type="password"
              value={tokenInput}
              onChange={(event) => onTokenInput(event.target.value)}
              placeholder="ghp_... or github_pat_..."
              className="mt-2 w-full rounded-2xl border border-parchment-200 bg-white px-3 py-2 text-sm text-ink-700 focus:border-accent-400 focus:outline-none"
            />
          </label>
          <p className="mt-2 text-xs text-ink-500">
            GitHub.com only for now. Fine-grained token with read-only repository access is recommended.
          </p>
          <div className="mt-5">
            <button
              type="button"
              onClick={() => {
                if (tokenInput.trim().length === 0) {
                  onShowTokenHint();
                  return;
                }
                onVerifyGitHub(tokenInput);
              }}
              disabled={githubVerifying}
              className="inline-flex items-center rounded-2xl bg-accent-600 px-4 py-2.5 text-sm font-semibold text-white shadow-paper disabled:opacity-60"
            >
              {githubVerifying ? "Reading your GitHub activity..." : "Verify GitHub"}
            </button>
          </div>
          {showTokenHint && tokenInput.trim().length === 0 ? (
            <p className="mt-2 text-xs text-amber-700">Paste your GitHub token to continue.</p>
          ) : null}
          <div className="mt-3">
            <button
              type="button"
              onClick={onSkipGitHub}
              disabled={githubVerifying}
              className="text-sm font-medium text-ink-500 underline-offset-2 hover:text-ink-700 hover:underline disabled:opacity-60"
            >
              Skip for now
            </button>
          </div>
          <div className="mt-4">
            <p className="text-xs text-ink-500">
              Need help creating a GitHub token?{" "}
              <button
                type="button"
                onClick={onOpenHelpModal}
                className="font-medium text-accent-700 underline-offset-2 hover:underline"
              >
                Show steps
              </button>
            </p>
          </div>
        </SetupStage>
      );
    case "verify-github":
      return (
        <SetupStage
          title="GitHub verified"
          body="GitHub is connected. Katha can now find the story in your work."
          status={githubVerifying ? "Reading your GitHub trail..." : "Connected account"}
        >
          <motion.div
            initial={{ opacity: 0, scale: 0.98 }}
            animate={{ opacity: 1, scale: 1 }}
            className="rounded-2xl border border-emerald-200 bg-emerald-50/80 p-4"
          >
            <p className="text-sm font-semibold text-emerald-900">
              @{githubVerification?.username || status?.githubUsername || "github-user"}
            </p>
            <p className="mt-1 text-xs text-emerald-800">
              Sample activity: {githubVerification?.sampleActivityCount ?? status?.sampleActivityCount ?? 0}
            </p>
            {githubVerification?.errorMessage ? (
              <p className="mt-2 text-xs text-amber-700">{githubVerification.errorMessage}</p>
            ) : null}
          </motion.div>
          <SetupActionPanel
            primaryLabel="Choose activity range"
            primaryAction={() => onSelectRange(selectedRange || "weekly")}
          />
          <div className="mt-3">
            <button
              type="button"
              onClick={onRemoveGitHubToken}
              className="text-xs font-medium text-rose-700 underline-offset-2 hover:underline"
            >
              Remove token
            </button>
          </div>
        </SetupStage>
      );
    case "choose-range":
      return (
        <SetupStage
          title="Choose activity range"
          body="Pick the chapter window Katha should read first."
          status="Default: This Week"
        >
          <div className="grid grid-cols-2 gap-2">
            {[
              { id: "weekly", label: "This Week" },
              { id: "monthly", label: "This Month" },
              { id: "ytd", label: "Year to Date" },
              { id: "custom", label: "Custom" },
            ].map((option) => (
              <button
                key={option.id}
                type="button"
                onClick={() => onSelectRange(option.id)}
                className={`rounded-2xl border px-3 py-2 text-sm ${
                  selectedRange === option.id
                    ? "border-accent-500 bg-accent-50 text-accent-800"
                    : "border-parchment-200 bg-white text-ink-700"
                }`}
              >
                {option.label}
              </button>
            ))}
          </div>
          <p className="mt-3 text-xs text-ink-500">Finding the fragments of your story...</p>
        </SetupStage>
      );
    case "ready":
      return (
        <SetupStage
          title="Ready to write first Katha"
          body="Your local writer is ready. Your work can now be told as a story."
          status="Setup complete"
        >
          <SuccessPulse />
          <TestKathaPreview preview={status?.testPreview} />
          <SetupActionPanel primaryLabel="Write my first Katha" primaryAction={onWriteFirstKatha} />
        </SetupStage>
      );
    default:
      return null;
  }
}

function SuccessPulse() {
  return (
    <motion.div
      initial={{ opacity: 0, scale: 0.96 }}
      animate={{ opacity: 1, scale: 1 }}
      transition={{ duration: 0.35, ease: "easeOut" }}
      className="rounded-2xl border border-emerald-200 bg-emerald-50/80 p-3"
    >
      <motion.div
        initial={{ opacity: 0, y: 4 }}
        animate={{ opacity: 1, y: 0 }}
        transition={{ duration: 0.25, delay: 0.08 }}
        className="text-sm font-medium text-emerald-800"
      >
        ✓ Local writer connected successfully.
      </motion.div>
    </motion.div>
  );
}

function errorTitle(stage: JourneyStage): string {
  if (stage === "local-ai") return "I couldn't start your local writer yet.";
  if (stage === "connect-github" || stage === "verify-github")
    return "I couldn't verify GitHub yet.";
  return "I couldn't finish this setup step yet.";
}

function fallbackSuggestions(stage: JourneyStage): string[] {
  if (stage === "local-ai") {
    return [
      "Try opening Ollama manually.",
      "Then click Retry.",
      "Restart Katha if needed.",
    ];
  }
  if (stage === "connect-github" || stage === "verify-github") {
    return [
      "Check token permissions and copy it again.",
      "Try Verify GitHub once more.",
    ];
  }
  if (stage === "choose-range") {
    return ["Check your internet connection.", "Click Retry."];
  }
  return ["Click Retry to continue setup."];
}
