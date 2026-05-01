import { useState } from "react";
import type {
  GitHubVerificationResult,
  GitLabVerificationResult,
  LocalAIDiagnostics,
  SetupStatus,
} from "../../types";
import { SetupWizard } from "./SetupWizard";

type Props = {
  status: SetupStatus | null;
  inProgress: boolean;
  activeIndex: number;
  activeMessage: string;
  onSetup: () => void;
  onRetry: () => void;
  onTestAgain: () => void;
  testingModel: boolean;
  onDismissSetup: () => void;
  onVerifyGitHub: (token: string) => void;
  onSkipSource: () => void;
  onOpenGitHubTokenSettings: () => void;
  onRemoveGitHubToken: () => void;
  onVerifyGitLab: (args: {
    host: string;
    token: string;
    scope: string;
    groupPath: string;
    projectPaths: string;
    includeArchived: boolean;
    includeMergeRequests: boolean;
    includeIssues: boolean;
  }) => void;
  onOpenGitLabTokenSettings: (host: string) => void;
  onRemoveGitLabToken: () => void;
  githubVerification: GitHubVerificationResult | null;
  githubVerifying: boolean;
  gitlabVerification: GitLabVerificationResult | null;
  gitlabVerifying: boolean;
  showDetails: boolean;
  onToggleDetails: () => void;
  localAIDiagnostics: LocalAIDiagnostics | null;
  onRecheckLocalWriter: () => void;
  setupProbeBusy: boolean;
  savedOllamaHost: string;
  onOllamaHostSaved: (host: string) => void;
};

export function SetupScreen({
  status,
  inProgress,
  activeIndex: _activeIndex,
  activeMessage,
  onSetup,
  onRetry,
  onTestAgain,
  testingModel,
  onDismissSetup,
  onVerifyGitHub,
  onSkipSource,
  onOpenGitHubTokenSettings,
  onRemoveGitHubToken,
  onVerifyGitLab,
  onOpenGitLabTokenSettings,
  onRemoveGitLabToken,
  githubVerification,
  githubVerifying,
  gitlabVerification,
  gitlabVerifying,
  showDetails,
  onToggleDetails,
  localAIDiagnostics,
  onRecheckLocalWriter,
  setupProbeBusy,
  savedOllamaHost,
  onOllamaHostSaved,
}: Props) {
  const [welcomeDismissed, setWelcomeDismissed] = useState(false);

  return (
    <SetupWizard
      status={status}
      inProgress={inProgress}
      activeMessage={activeMessage}
      onSetup={onSetup}
      onRetry={onRetry}
      onTestAgain={onTestAgain}
      testingModel={testingModel}
      onDismissSetup={onDismissSetup}
      onVerifyGitHub={onVerifyGitHub}
      onSkipSource={onSkipSource}
      onOpenGitHubTokenSettings={onOpenGitHubTokenSettings}
      onRemoveGitHubToken={onRemoveGitHubToken}
      onRemoveGitLabToken={onRemoveGitLabToken}
      onVerifyGitLab={onVerifyGitLab}
      onOpenGitLabTokenSettings={onOpenGitLabTokenSettings}
      githubVerification={githubVerification}
      githubVerifying={githubVerifying}
      gitlabVerification={gitlabVerification}
      gitlabVerifying={gitlabVerifying}
      showDetails={showDetails}
      onToggleDetails={onToggleDetails}
      welcomeDismissed={welcomeDismissed}
      onDismissWelcome={() => setWelcomeDismissed(true)}
      localAIDiagnostics={localAIDiagnostics}
      onRecheckLocalWriter={onRecheckLocalWriter}
      setupProbeBusy={setupProbeBusy}
      savedOllamaHost={savedOllamaHost}
      onOllamaHostSaved={onOllamaHostSaved}
    />
  );
}
