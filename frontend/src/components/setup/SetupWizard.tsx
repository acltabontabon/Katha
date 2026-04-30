import { motion } from "framer-motion";
import { AnimatePresence } from "../ui/AnimatePresence";
import type { SetupStatus } from "../../types";
import { SetupActionPanel } from "./SetupActionPanel";
import { SetupErrorPanel } from "./SetupErrorPanel";
import { SetupIllustration } from "./SetupIllustration";
import { SetupProgress } from "./SetupProgress";
import { SetupStage } from "./SetupStage";
import { TestKathaPreview } from "./TestKathaPreview";
import {
  deriveJourneyStage,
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
  onContinue: () => void;
  onOpenOllama: () => void;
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
  onContinue,
  onOpenOllama,
  showDetails,
  onToggleDetails,
  welcomeDismissed,
  onDismissWelcome,
}: Props) {
  const activeStage = deriveJourneyStage(status, !welcomeDismissed);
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
    onContinue,
    onOpenOllama,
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
  onContinue,
  onOpenOllama,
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
  onContinue: () => void;
  onOpenOllama: () => void;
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
    case "check":
      return (
        <SetupStage
          title="Finding your local writer"
          body="Katha is checking if Ollama is already installed and ready."
          status={inProgress ? activeMessage : status?.progressMessage}
        >
          <SetupActionPanel
            primaryLabel={inProgress ? "Checking..." : "Check again"}
            primaryAction={onSetup}
            primaryDisabled={inProgress}
          />
        </SetupStage>
      );
    case "install":
      return (
        <SetupStage
          title="Install or locate Ollama"
          body="Katha can help install Ollama through Homebrew if available. If Homebrew is unavailable, use the official Ollama download and terminal guidance."
          status={status?.installed ? "Ollama is already installed." : "Ollama is missing."}
        >
          {!status?.installed ? (
            <div className="rounded-2xl border border-parchment-200 bg-parchment-100/60 p-3 text-xs text-ink-600">
              <p>Official download: https://ollama.com/download</p>
              <p className="mt-1">Terminal: brew install ollama</p>
            </div>
          ) : null}
          <SetupActionPanel
            primaryLabel={inProgress ? "Installing..." : "Install Ollama"}
            primaryAction={onSetup}
            primaryDisabled={inProgress}
            secondaryLabel={status?.canOpenOllama ? "Open Ollama" : undefined}
            secondaryAction={status?.canOpenOllama ? onOpenOllama : undefined}
          />
        </SetupStage>
      );
    case "start":
      return (
        <SetupStage
          title="Starting your local writer"
          body="Ollama is installed. Katha is starting it so it can help write your stories."
          status={inProgress ? activeMessage : status?.progressMessage}
        >
          <SetupActionPanel
            primaryLabel={inProgress ? "Starting..." : "Start Ollama"}
            primaryAction={onSetup}
            primaryDisabled={inProgress}
            secondaryLabel={status?.canOpenOllama ? "Open Ollama" : undefined}
            secondaryAction={status?.canOpenOllama ? onOpenOllama : undefined}
          />
        </SetupStage>
      );
    case "model":
      return (
        <SetupStage
          title="Preparing the storytelling model"
          body="Katha uses a lightweight local model so your activity can be turned into a readable story."
          status={`Model: ${status?.modelName || "llama3.2:3b"}`}
        >
          <SetupActionPanel
            primaryLabel={inProgress ? "Downloading..." : "Download model"}
            primaryAction={onSetup}
            primaryDisabled={inProgress}
          />
        </SetupStage>
      );
    case "test":
      return (
        <SetupStage
          title="Writing a test Katha"
          body="Katha is asking your local model to write a short test story."
          status={testingModel ? "Running model test..." : status?.progressMessage}
        >
          <TestKathaPreview preview={status?.testPreview} />
          <SetupActionPanel
            primaryLabel={testingModel ? "Testing..." : "Test again"}
            primaryAction={onTestAgain}
            primaryDisabled={testingModel}
            secondaryLabel="Run full setup"
            secondaryAction={onSetup}
            secondaryDisabled={inProgress}
          />
        </SetupStage>
      );
    case "ready":
      return (
        <SetupStage
          title="Ready to write your Katha"
          body="Your local writer is ready. Your work can now be told as a story."
          status="Setup complete"
        >
          <SuccessPulse />
          <TestKathaPreview preview={status?.testPreview} />
          <SetupActionPanel primaryLabel="Continue to Katha" primaryAction={onContinue} />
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
  if (stage === "start") return "I couldn't start your local writer yet.";
  if (stage === "model") return "The model download did not finish.";
  return "I couldn't finish this setup step yet.";
}

function fallbackSuggestions(stage: JourneyStage): string[] {
  if (stage === "start") {
    return [
      "Try opening Ollama manually.",
      "Then click Retry.",
      "Restart Katha if needed.",
    ];
  }
  if (stage === "model") {
    return ["Check your internet connection.", "Click Retry."];
  }
  return ["Click Retry to continue setup."];
}
