import type { SetupStatus } from "../../types";

export const journeyStages = [
  "welcome",
  "local-ai",
  "connect-github",
  "ready",
] as const;

export type JourneyStage = (typeof journeyStages)[number];

export const journeyStageLabels: Record<JourneyStage, string> = {
  welcome: "Welcome",
  "local-ai": "Local AI",
  "connect-github": "Connect GitHub",
  ready: "Ready",
};

export type JourneyStepState = "pending" | "active" | "complete" | "failed";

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
  if (!status.githubConnected) {
    return "connect-github";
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
      return "connect-github";
    case "Verify GitHub access":
      return "connect-github";
    case "Choose activity range":
      return "ready";
    case "Ready to write your Katha":
      return "ready";
    default:
      return "local-ai";
  }
}
