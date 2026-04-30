import { motion } from "framer-motion";
import { useMemo, useState } from "react";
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
  const [showInstructions, setShowInstructions] = useState(false);

  const [rangeConfirmed, setRangeConfirmed] = useState(false);
  const activeStage = useMemo(() => {
    if (!status) return "local-ai" as const;
    if (!welcomeDismissed && !status.localAIReady) return "welcome" as const;
    if (!status.localAIReady) return "local-ai" as const;
    if (!status.githubConnected) return "connect-github" as const;
    if (!rangeConfirmed && githubVerification?.connected) return "verify-github" as const;
    if (!rangeConfirmed) return "choose-range" as const;
    return "ready" as const;
  }, [status, rangeConfirmed, githubVerification?.connected]);
  const failedStage = status?.errorMessage
    ? stageFromBackendStep(status.currentStep)
    : null;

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
    showInstructions,
    onToggleInstructions: () => setShowInstructions((prev) => !prev),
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
    <section className="mx-auto flex h-[calc(100vh-9rem)] w-full max-w-5xl min-h-[34rem] items-center">
      <div className="grid h-full w-full max-h-[calc(100vh-9rem)] grid-cols-1 overflow-hidden rounded-3xl border border-parchment-200/90 bg-parchment-50/95 shadow-paper lg:grid-cols-[1.2fr_0.8fr]">
        <div className="flex min-h-0 flex-col">
          <div className="min-h-0 flex-1 overflow-auto px-6 py-6 sm:px-8">
            <AnimatePresence mode="wait" initial={false}>
              <div key={activeStage}>{stageNode}</div>
            </AnimatePresence>
          </div>
        </div>
        <aside className="border-t border-parchment-200/80 bg-parchment-100/55 px-5 py-6 lg:border-l lg:border-t-0">
          <div className="space-y-4">
            <SetupIllustration stage={activeStage} />
            <p className="text-xs font-semibold uppercase tracking-wide text-ink-500">
              Setup journey
            </p>
            <SetupProgress activeStage={activeStage} failedStage={failedStage} />
          </div>
        </aside>
      </div>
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
  showInstructions,
  onToggleInstructions,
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
  showInstructions: boolean;
  onToggleInstructions: () => void;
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
      <SetupStage
        title="Welcome to Katha"
        body="Katha uses local AI to turn your development activity into readable stories. Before writing your first chapter, let's prepare your local writer."
      >
        <SetupActionPanel
          primaryLabel="Start setup"
          primaryAction={() => {
            onDismissWelcome();
            onSetup();
          }}
        />
      </SetupStage>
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
          <div className="mt-4 flex flex-wrap gap-2">
            <button
              type="button"
              onClick={() => onVerifyGitHub(tokenInput)}
              disabled={githubVerifying || tokenInput.trim().length === 0}
              className="inline-flex items-center rounded-2xl bg-accent-600 px-4 py-2.5 text-sm font-semibold text-white shadow-paper disabled:opacity-60"
            >
              {githubVerifying ? "Verifying..." : "Verify GitHub"}
            </button>
            <button
              type="button"
              onClick={onSkipGitHub}
              className="inline-flex items-center rounded-2xl border border-parchment-200 bg-parchment-50 px-4 py-2.5 text-sm font-medium text-ink-700"
            >
              Skip for now
            </button>
            <button
              type="button"
              onClick={onOpenGitHubTokenSettings}
              className="inline-flex items-center rounded-2xl border border-parchment-200 bg-parchment-50 px-4 py-2.5 text-sm font-medium text-ink-700"
            >
              Open GitHub token settings
            </button>
            <button
              type="button"
              onClick={onRemoveGitHubToken}
              className="inline-flex items-center rounded-2xl border border-rose-200 bg-rose-50 px-4 py-2.5 text-sm font-medium text-rose-700"
            >
              Remove token
            </button>
            <button
              type="button"
              onClick={onToggleInstructions}
              className="inline-flex items-center rounded-2xl border border-parchment-200 bg-parchment-50 px-4 py-2.5 text-sm font-medium text-ink-700"
            >
              {showInstructions ? "Hide token instructions" : "Show token instructions"}
            </button>
          </div>
          <AnimatePresence initial={false}>
            {showInstructions && (
              <motion.div
                initial={{ opacity: 0, y: 6 }}
                animate={{ opacity: 1, y: 0 }}
                exit={{ opacity: 0, y: -6 }}
                className="mt-4 rounded-2xl border border-parchment-200 bg-parchment-100/70 p-3 text-sm text-ink-700"
              >
                <ol className="list-inside list-decimal space-y-1">
                  <li>Go to GitHub Settings → Developer settings.</li>
                  <li>Open Personal access tokens → Fine-grained tokens.</li>
                  <li>Generate new token and select repositories to include.</li>
                  <li>Grant read-only access needed for activity.</li>
                  <li>Copy the token and paste it here.</li>
                </ol>
              </motion.div>
            )}
          </AnimatePresence>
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
