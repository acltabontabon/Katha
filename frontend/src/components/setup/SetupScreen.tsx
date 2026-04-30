import { useEffect, useState } from "react";
import type { SetupStatus } from "../../types";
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
  onContinue: () => void;
  onOpenOllama: () => void;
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
  onContinue,
  onOpenOllama,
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
      onContinue={onContinue}
      onOpenOllama={onOpenOllama}
      showDetails={showDetails}
      onToggleDetails={onToggleDetails}
      welcomeDismissed={welcomeDismissed}
      onDismissWelcome={() => setWelcomeDismissed(true)}
    />
  );
}
