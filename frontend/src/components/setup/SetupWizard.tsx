import { motion } from "framer-motion";
import { useMemo, useState } from "react";
import { Check } from "lucide-react";
import { AnimatePresence } from "../ui/AnimatePresence";
import type {
  GitHubVerificationResult,
  GitLabVerificationResult,
  LocalAIDiagnostics,
  SetupStatus,
} from "../../types";
import { KathaArchiveDivider } from "../KathaArchiveDivider";
import { ConnectSourcePanel } from "./ConnectSourcePanel";
import { SetupActionPanel } from "./SetupActionPanel";
import { SetupErrorPanel } from "./SetupErrorPanel";
import { LocalAiSetupPanel } from "./LocalAiSetupPanel";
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
  onDismissSetup: () => void;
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
  welcomeDismissed: boolean;
  onDismissWelcome: () => void;
  localAIDiagnostics: LocalAIDiagnostics | null;
  onRecheckLocalWriter: () => void;
  setupProbeBusy: boolean;
};

export function SetupWizard({
  status,
  inProgress,
  activeMessage,
  onSetup,
  onRetry,
  onTestAgain,
  testingModel,
  onDismissSetup,
  onVerifyGitHub,
  onOpenGitHubTokenSettings,
  onRemoveGitHubToken,
  onRemoveGitLabToken,
  onVerifyGitLab,
  githubVerification,
  githubVerifying,
  gitlabVerification,
  gitlabVerifying,
  welcomeDismissed,
  onDismissWelcome,
  localAIDiagnostics,
  onRecheckLocalWriter,
  setupProbeBusy,
}: Props) {
  const [tokenInput, setTokenInput] = useState("");
  const [showHelpModal, setShowHelpModal] = useState(false);
  const [showTokenHint, setShowTokenHint] = useState(false);

  const activeStage = useMemo(() => {
    if (!welcomeDismissed) return "welcome" as const;
    if (!status) return "local-ai" as const;
    const runtimeReady =
      localAIDiagnostics?.canGenerate === true &&
      (localAIDiagnostics.modelAvailable || status.modelAvailable);
    if (!runtimeReady) return "local-ai" as const;
    if (!(status.githubConnected || status.gitlabConnected)) return "connect-source" as const;
    return "ready" as const;
  }, [localAIDiagnostics, status, welcomeDismissed]);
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
    onDismissSetup,
    tokenInput,
    onTokenInput: setTokenInput,
    onVerifyGitHub,
    onRemoveGitHubToken,
    onRemoveGitLabToken,
    onVerifyGitLab,
    onOpenHelpModal: () => setShowHelpModal(true),
    showTokenHint,
    onShowTokenHint: () => setShowTokenHint(true),
    githubVerification,
    githubVerifying,
    gitlabVerification,
    gitlabVerifying,
    onDismissWelcome,
    localAIDiagnostics,
    onRecheckLocalWriter,
    setupProbeBusy,
  });

  return (
    <section className="mx-auto flex h-[calc(100vh-96px)] w-full max-w-[1140px] px-5 py-4 lg:px-7 lg:py-5">
      <div className="grid h-full w-full max-h-[calc(100vh-96px)] grid-cols-1 overflow-hidden rounded-3xl border border-parchment-200/80 bg-parchment-50/95 shadow-paper lg:grid-cols-[65%_35%]">
        <div className="flex min-h-0 min-w-0 flex-col">
          <div
            className={`mx-auto flex min-h-0 min-w-0 w-full max-w-[740px] flex-1 flex-col px-6 sm:px-8 ${
              activeStage === "local-ai" ? "pt-4 pb-5 sm:pt-5 sm:pb-6" : "py-5 sm:py-6"
            } ${activeStage === "local-ai" ? "overflow-hidden" : "overflow-y-auto"}`}
          >
            <AnimatePresence mode="wait" initial={false}>
              <div key={activeStage} className="flex h-full min-h-0 flex-1 flex-col">
                {stageNode}
              </div>
            </AnimatePresence>
          </div>
        </div>
        <aside className="flex min-h-0 flex-col bg-parchment-100/35 px-6 py-6 lg:h-full lg:border-l lg:border-t-0">
          <div className="-mx-6 mb-1 px-6 lg:hidden">
            <KathaArchiveDivider variant="compact" />
          </div>
          <div
            className={`flex min-h-0 flex-1 flex-col gap-4 ${
              isWelcomeStage || activeStage === "connect-source"
                ? "lg:min-h-0 lg:gap-5"
                : ""
            }`}
          >
            <div className="shrink-0 space-y-4">
              <SetupIllustration stage={activeStage} />
              <p className="text-xs font-semibold uppercase tracking-wide text-ink-500">
                Your setup journey
              </p>
              <SetupProgress activeStage={activeStage} failedStage={failedStage} compact={isWelcomeStage} />
            </div>
            {isWelcomeStage ? (
              <div className="mt-auto min-h-0 shrink-0 pt-2 lg:pt-7">
                <KathaArchiveDivider variant="compact" className="mb-6 lg:mb-7" />
                <p className="text-sm leading-relaxed text-ink-600">
                  We&apos;ll check your local tools, connect your workspace, and prepare your first
                  story.
                </p>
              </div>
            ) : null}
            {activeStage === "connect-source" ? (
              <div className="mt-auto min-h-0 shrink-0 pt-2 lg:pt-7">
                <KathaArchiveDivider variant="compact" className="mb-6 lg:mb-7" />
                <p className="text-xs font-semibold uppercase tracking-wide text-ink-500">
                  Next in your story
                </p>
                <p className="mt-2 text-sm leading-relaxed text-ink-600">
                  After your source is connected, Katha will gather recent activity and shape it into
                  your first chapter.
                </p>
              </div>
            ) : null}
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
              <div className="px-5 py-4">
                <h3 className="font-serif text-2xl font-semibold text-ink-900">
                  Access tokens (read-only)
                </h3>
              </div>
              <KathaArchiveDivider variant="compact" />
              <div className="max-h-[60vh] space-y-6 overflow-y-auto px-5 py-4 text-sm leading-6 text-ink-700">
                <section>
                  <p className="mb-2 font-semibold text-ink-900">GitHub</p>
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
                </section>
                <section>
                  <p className="mb-2 font-semibold text-ink-900">GitLab</p>
                  <p className="mb-2">
                    Create a GitLab personal access token with read-only access. Suggested scopes:{" "}
                    <code className="rounded bg-parchment-100 px-1">read_api</code>,{" "}
                    <code className="rounded bg-parchment-100 px-1">read_repository</code>.
                  </p>
                  <p className="mb-2">
                    Works with GitLab.com and self-managed GitLab. Token stays local on this device.
                    Katha only reads activity — it does not write to GitLab.
                  </p>
                  <p>Create a token in your GitLab browser (User Settings → Access tokens).</p>
                </section>
              </div>
              <KathaArchiveDivider variant="compact" />
              <div className="flex items-center justify-between px-5 py-4">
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
  activeMessage: _activeMessage,
  onSetup,
  onRetry,
  onTestAgain,
  testingModel,
  onDismissSetup,
  tokenInput,
  onTokenInput,
  onVerifyGitHub,
  onRemoveGitHubToken,
  onRemoveGitLabToken,
  onVerifyGitLab,
  onOpenHelpModal,
  showTokenHint,
  onShowTokenHint,
  githubVerification,
  githubVerifying,
  gitlabVerification,
  gitlabVerifying,
  onDismissWelcome,
  localAIDiagnostics,
  onRecheckLocalWriter,
  setupProbeBusy,
}: {
  stage: JourneyStage;
  status: SetupStatus | null;
  inProgress: boolean;
  activeMessage: string;
  onSetup: () => void;
  onRetry: () => void;
  onTestAgain: () => void;
  testingModel: boolean;
  onDismissSetup: () => void;
  tokenInput: string;
  onTokenInput: (value: string) => void;
  onVerifyGitHub: (token: string) => void;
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
  onOpenHelpModal: () => void;
  showTokenHint: boolean;
  onShowTokenHint: () => void;
  githubVerification: GitHubVerificationResult | null;
  githubVerifying: boolean;
  gitlabVerification: GitLabVerificationResult | null;
  gitlabVerifying: boolean;
  onDismissWelcome: () => void;
  localAIDiagnostics: LocalAIDiagnostics | null;
  onRecheckLocalWriter: () => void;
  setupProbeBusy: boolean;
}) {
  if (stage === "welcome") {
    return (
      <motion.div
        initial={{ opacity: 0, scale: 0.98 }}
        animate={{ opacity: 1, scale: 1 }}
        exit={{ opacity: 0, y: -12 }}
        transition={{ duration: 0.35, ease: "easeOut" }}
        className="flex h-full min-h-0 flex-col items-center justify-center"
      >
        <div className="mx-auto max-w-2xl space-y-4 px-1 text-center sm:px-0">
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
        />
        <SetupActionPanel
          primaryLabel="Retry setup"
          primaryAction={onRetry}
          primaryDisabled={inProgress}
        />
      </SetupStage>
    );
  }

  switch (stage) {
    case "local-ai":
      return (
        <motion.div
          key="local-ai-flow"
          initial={{ opacity: 0, y: 8 }}
          animate={{ opacity: 1, y: 0 }}
          exit={{ opacity: 0, y: -6 }}
          transition={{ duration: 0.2, ease: "easeOut" }}
          className="flex min-h-0 min-w-0 flex-1 flex-col"
        >
          <LocalAiSetupPanel
            status={status}
            inProgress={inProgress}
            onSetup={onSetup}
            diagnostics={localAIDiagnostics}
            onCheckAgain={onRecheckLocalWriter}
            checkBusy={setupProbeBusy}
          />
        </motion.div>
      );
    case "connect-source":
      return (
        <SetupStage
          rhythm="connect"
          title="Connect a source"
          body="Choose where Katha should read your work activity from. Your token stays on this Mac, and Katha only reads activity."
        >
          <ConnectSourcePanel
            status={status}
            tokenInput={tokenInput}
            onTokenInput={onTokenInput}
            onVerifyGitHub={onVerifyGitHub}
            githubVerification={githubVerification}
            githubVerifying={githubVerifying}
            gitlabVerification={gitlabVerification}
            gitlabVerifying={gitlabVerifying}
            onVerifyGitLab={onVerifyGitLab}
            showTokenHint={showTokenHint}
            onShowTokenHint={onShowTokenHint}
            onOpenHelpModal={onOpenHelpModal}
            onUnlinkGitHub={() => void onRemoveGitHubToken()}
            onUnlinkGitLab={() => void onRemoveGitLabToken()}
          />
        </SetupStage>
      );
    case "ready":
      return (
        <SetupStage
          title="You're ready"
          body="Local AI and your source are connected. Pick a time range in the toolbar, then generate your Katha on the main screen."
          status="Setup complete"
        >
          <SuccessPulse />
          <TestKathaPreview preview={status?.testPreview} />
          <SetupActionPanel primaryLabel="Back to Katha" primaryAction={onDismissSetup} />
          <div className="mt-3 flex flex-wrap gap-x-4 gap-y-2">
            {status?.githubConnected ? (
              <button
                type="button"
                onClick={onRemoveGitHubToken}
                className="text-xs font-medium text-rose-700 underline-offset-2 hover:underline"
              >
                Remove GitHub token
              </button>
            ) : null}
            {status?.gitlabConnected ? (
              <button
                type="button"
                onClick={onRemoveGitLabToken}
                className="text-xs font-medium text-rose-700 underline-offset-2 hover:underline"
              >
                Remove GitLab token
              </button>
            ) : null}
          </div>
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
  if (stage === "connect-source") return "I couldn't verify your source yet.";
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
  if (stage === "connect-source") {
    return [
      "Check token permissions and copy it again.",
      "Try verifying GitHub or GitLab once more.",
    ];
  }
  return ["Click Retry to continue setup."];
}
