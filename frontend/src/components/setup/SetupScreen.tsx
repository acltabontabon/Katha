import { useEffect, useState } from "react";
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
}: Props) {
  const [welcomeDismissed, setWelcomeDismissed] = useState(false);

  useEffect(() => {
    if (status?.installed || status?.running || status?.modelAvailable || status?.testPassed) {
      setWelcomeDismissed(true);
    }
  }, [status?.installed, status?.running, status?.modelAvailable, status?.testPassed]);

  return (
    <SetupWizard
      status={status}
      inProgress={inProgress}
      activeMessage={activeMessage}
      onSetup={onSetup}
      onRetry={onRetry}
      onTestAgain={onTestAgain}
      testingModel={testingModel}
      onWriteFirstKatha={onWriteFirstKatha}
      onOpenOllama={onOpenOllama}
      onVerifyGitHub={onVerifyGitHub}
      onSkipGitHub={onSkipGitHub}
      onOpenGitHubTokenSettings={onOpenGitHubTokenSettings}
      onRemoveGitHubToken={onRemoveGitHubToken}
      selectedRange={selectedRange}
      onSelectRange={onSelectRange}
      githubVerification={githubVerification}
      githubVerifying={githubVerifying}
      showDetails={showDetails}
      onToggleDetails={onToggleDetails}
      welcomeDismissed={welcomeDismissed}
      onDismissWelcome={() => setWelcomeDismissed(true)}
    />
  );
}
