import type { SetupStatus } from "../../types";

export const journeyStages = [
  "welcome",
  "local-ai",
  "connect-github",
  "verify-github",
  "choose-range",
  "ready",
] as const;

export type JourneyStage = (typeof journeyStages)[number];

export const journeyStageLabels: Record<JourneyStage, string> = {
  welcome: "Welcome",
  "local-ai": "Local AI",
  "connect-github": "Connect GitHub",
  "verify-github": "Verify",
  "choose-range": "Range",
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
  if (status.githubConnected && !status.sampleActivityCount && !status.setupCompleted) {
    return "verify-github";
  }
  if (status.githubConnected && status.selectedDefaultRange === "") {
    return "choose-range";
  }
  return "ready";
}

export function stageFromBackendStep(step: string): JourneyStage {
  switch (step) {
    case "Installing Ollama if needed":
      return "local-ai";
    case "Starting Ollama":
      return "local-ai";
    case "Downloading lightweight model":
      return "local-ai";
    case "Testing story generation":
      return "local-ai";
    case "Connect GitHub":
      return "connect-github";
    case "Verify GitHub access":
      return "verify-github";
    case "Choose activity range":
      return "choose-range";
    case "Ready to write your Katha":
      return "ready";
    default:
      return "local-ai";
  }
}
