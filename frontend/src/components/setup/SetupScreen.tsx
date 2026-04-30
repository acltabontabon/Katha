import { useState } from "react";
import type { GitHubVerificationResult, SetupStatus } from "../../types";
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
  onSkipGitHub: () => void;
  onOpenGitHubTokenSettings: () => void;
  onRemoveGitHubToken: () => void;
  githubVerification: GitHubVerificationResult | null;
  githubVerifying: boolean;
  showDetails: boolean;
  onToggleDetails: () => void;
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
  onSkipGitHub,
  onOpenGitHubTokenSettings,
  onRemoveGitHubToken,
  githubVerification,
  githubVerifying,
  showDetails,
  onToggleDetails,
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
      onSkipGitHub={onSkipGitHub}
      onOpenGitHubTokenSettings={onOpenGitHubTokenSettings}
      onRemoveGitHubToken={onRemoveGitHubToken}
      githubVerification={githubVerification}
      githubVerifying={githubVerifying}
      showDetails={showDetails}
      onToggleDetails={onToggleDetails}
      welcomeDismissed={welcomeDismissed}
      onDismissWelcome={() => setWelcomeDismissed(true)}
    />
  );
}
