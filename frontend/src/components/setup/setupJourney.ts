import type { SetupStatus } from "../../types";

export const journeyStages = [
  "welcome",
  "check",
  "install",
  "start",
  "model",
  "test",
  "ready",
] as const;

export type JourneyStage = (typeof journeyStages)[number];

export const journeyStageLabels: Record<JourneyStage, string> = {
  welcome: "Welcome",
  check: "Check",
  install: "Install",
  start: "Start",
  model: "Model",
  test: "Test",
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

  if (!status) return "check";

  if (status.errorMessage) {
    return stageFromBackendStep(status.currentStep);
  }

  if (status.installed && status.running && status.modelAvailable && status.testPassed) {
    return "ready";
  }
  if (status.installed && status.running && status.modelAvailable && !status.testPassed) {
    return "test";
  }
  if (status.installed && status.running && !status.modelAvailable) {
    return "model";
  }
  if (status.installed && !status.running) {
    return "start";
  }
  if (!status.installed) {
    return "install";
  }

  return "check";
}

export function stageFromBackendStep(step: string): JourneyStage {
  switch (step) {
    case "Installing Ollama if needed":
      return "install";
    case "Starting Ollama":
      return "start";
    case "Downloading lightweight model":
      return "model";
    case "Testing story generation":
      return "test";
    case "Ready to write your Katha":
      return "ready";
    default:
      return "check";
  }
}
