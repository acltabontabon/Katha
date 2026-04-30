import { motion } from "framer-motion";
import { BookOpen, Loader2 } from "lucide-react";
import type { SetupStatus } from "../../types";
import { ReadyState } from "./ReadyState";
import { SetupErrorDetails } from "./SetupErrorDetails";
import { SetupProgress, setupStepLabels } from "./SetupProgress";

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
  activeIndex,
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
  const failed = Boolean(status?.errorMessage);
  const complete = Boolean(status?.testPassed);
  const failedIndex =
    failed && !complete ? mapStepToIndex(status?.currentStep ?? "") : null;

  return (
    <motion.section
      initial={{ opacity: 0, y: 8 }}
      animate={{ opacity: 1, y: 0 }}
      className="mx-auto flex max-h-[calc(100vh-10rem)] max-w-3xl flex-col overflow-y-auto rounded-3xl border border-parchment-200/80 bg-parchment-50/95 p-6 pb-8 shadow-paper sm:p-8 sm:pb-10"
    >
      <div className="mb-6 flex items-start gap-4">
        <div className="flex h-12 w-12 shrink-0 items-center justify-center rounded-2xl bg-parchment-100 shadow-paper">
          <BookOpen className="h-6 w-6 text-accent-600" />
        </div>
        <div>
          <h1 className="font-serif text-4xl font-semibold text-ink-900">Katha</h1>
          <p className="mt-1 text-base text-ink-500">Your work, told as a story.</p>
          <p className="mt-3 max-w-2xl text-sm text-ink-600">
            Katha uses local AI to turn your development activity into readable
            stories. Let&apos;s make sure your local writer is ready.
          </p>
          <p className="mt-2 max-w-2xl text-sm text-ink-500">
            This helps you reflect on your work, track progress, and prepare for
            performance reviews.
          </p>
        </div>
      </div>

      <SetupProgress
        activeIndex={inProgress ? activeIndex : complete ? setupStepLabels.length : 0}
        failedIndex={failedIndex}
        complete={complete}
        activeMessage={activeMessage}
      />

      {status && (
        <div className="mt-4 grid grid-cols-2 gap-2 text-xs">
          <div className="rounded-xl border border-parchment-200 bg-parchment-100/70 px-3 py-2 text-ink-600">
            Ollama:{" "}
            <span className={status.running ? "text-emerald-700" : "text-rose-700"}>
              {status.running ? "Running" : "Not running"}
            </span>
          </div>
          <div className="rounded-xl border border-parchment-200 bg-parchment-100/70 px-3 py-2 text-ink-600">
            Model:{" "}
            <span
              className={status.modelAvailable ? "text-emerald-700" : "text-amber-700"}
            >
              {status.modelAvailable ? "Ready" : "Not ready"}
            </span>
          </div>
        </div>
      )}

      <div className="mt-5 space-y-4 pb-2">
        {!complete && (
          <div className="flex flex-wrap items-center gap-2">
            <button
              type="button"
              onClick={onSetup}
              disabled={inProgress}
              className="inline-flex items-center gap-2 rounded-2xl bg-accent-600 px-4 py-2.5 text-sm font-semibold text-white shadow-paper disabled:opacity-65"
            >
              {inProgress ? (
                <>
                  <Loader2 className="h-4 w-4 animate-spin" />
                  Setting up...
                </>
              ) : (
                "Set up local AI"
              )}
            </button>
            {failed && (
              <button
                type="button"
                onClick={onRetry}
                className="inline-flex items-center rounded-2xl border border-parchment-200 bg-parchment-50 px-4 py-2.5 text-sm font-medium text-ink-700 shadow-sm"
              >
                Retry
              </button>
            )}
          </div>
        )}

        {failed && status && (
          <SetupErrorDetails
            errorMessage={status.errorMessage}
            actionableMessage={status.actionableMessage}
            suggestions={status.suggestedActions ?? []}
            canOpenOllama={status.canOpenOllama}
            onOpenOllama={onOpenOllama}
            details={status.details}
            showDetails={showDetails}
            onToggleDetails={onToggleDetails}
            onRetry={onRetry}
          />
        )}

        {complete && (
          <ReadyState
            onContinue={onContinue}
            onTestAgain={onTestAgain}
            testing={testingModel}
            testPreview={status?.testPreview}
          />
        )}
      </div>
    </motion.section>
  );
}

function mapStepToIndex(step: string): number | null {
  const index = setupStepLabels.findIndex((item) => item === step);
  return index >= 0 ? index : 0;
}

