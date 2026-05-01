import type { SetupStatus } from "../../types";

export const journeyStages = [
  "welcome",
  "local-ai",
  "connect-source",
  "ready",
] as const;

export type JourneyStage = (typeof journeyStages)[number];

export const journeyStageLabels: Record<JourneyStage, string> = {
  welcome: "Welcome",
  "local-ai": "Local setup",
  "connect-source": "Connect source",
  ready: "Ready",
};

export type JourneyStepState = "pending" | "active" | "complete" | "failed";

function sourceConnected(status: SetupStatus | null): boolean {
  if (!status) return false;
  return Boolean(status.githubConnected || status.gitlabConnected);
}

export function deriveJourneyStage(
  status: SetupStatus | null,
  showWelcome: boolean,
): JourneyStage {
  if (showWelcome && !status?.errorMessage && !status?.installed) {
    return "welcome";
  }

  if (!status) return "local-ai";

  if (status.errorMessage) {
    return stageFromBackendStep(status.currentStep);
  }

  if (!status.localAIReady) {
    return "local-ai";
  }
  if (!sourceConnected(status)) {
    return "connect-source";
  }
  return "ready";
}

export function stageFromBackendStep(step: string): JourneyStage {
  switch (step) {
    case "Checking Ollama":
    case "Checking local AI":
      return "local-ai";
    case "Installing Ollama":
    case "Installing Ollama if needed":
      return "local-ai";
    case "Starting Ollama":
      return "local-ai";
    case "Downloading model":
      return "local-ai";
    case "Loading model":
      return "local-ai";
    case "Running test":
    case "Testing story generation":
      return "local-ai";
    case "Completed":
      return "local-ai";
    case "Connect GitHub":
    case "Connect source":
      return "connect-source";
    case "Verify GitHub access":
    case "Verify GitLab access":
      return "connect-source";
    case "Choose activity range":
      return "ready";
    case "Ready to write your Katha":
      return "ready";
    default:
      return "local-ai";
  }
}
