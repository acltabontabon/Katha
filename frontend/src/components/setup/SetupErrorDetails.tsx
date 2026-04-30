import { motion } from "framer-motion";
import { AlertCircle } from "lucide-react";

type Props = {
  errorMessage: string;
  actionableMessage: string;
  suggestions: string[];
  canOpenOllama: boolean;
  onOpenOllama: () => void;
  details: string;
  showDetails: boolean;
  onToggleDetails: () => void;
  onRetry: () => void;
};

export function SetupErrorDetails({
  errorMessage,
  actionableMessage,
  suggestions,
  canOpenOllama,
  onOpenOllama,
  details,
  showDetails,
  onToggleDetails,
  onRetry,
}: Props) {
  return (
    <motion.div
      initial={{ opacity: 0, y: 8 }}
      animate={{ opacity: 1, y: 0 }}
      className="rounded-2xl border border-rose-200 bg-rose-50/90 p-4"
    >
      <div className="flex items-start gap-3">
        <AlertCircle className="mt-0.5 h-5 w-5 text-rose-600" />
        <div className="space-y-1">
          <p className="text-sm font-semibold text-rose-700">{errorMessage}</p>
          <p className="text-sm text-rose-700/90">{actionableMessage}</p>
          {suggestions.length > 0 && (
            <ul className="mt-2 list-disc space-y-1 pl-4 text-xs text-rose-700/90">
              {suggestions.map((item) => (
                <li key={item}>{item}</li>
              ))}
            </ul>
          )}
          <div className="mt-3 flex flex-wrap items-center gap-2">
            <button
              type="button"
              onClick={onRetry}
              className="rounded-xl bg-rose-600 px-3 py-1.5 text-xs font-semibold text-white"
            >
              Check Again
            </button>
            {canOpenOllama && (
              <button
                type="button"
                onClick={onOpenOllama}
                className="rounded-xl border border-rose-200 bg-rose-100 px-3 py-1.5 text-xs font-medium text-rose-700"
              >
                Open Ollama
              </button>
            )}
          </div>
          {details && (
            <button
              type="button"
              onClick={onToggleDetails}
              className="mt-2 text-xs font-medium text-rose-700 underline underline-offset-2"
            >
              {showDetails ? "Hide details" : "Show details"}
            </button>
          )}
          {showDetails && details && (
            <pre className="mt-2 overflow-auto rounded-xl border border-rose-200 bg-rose-100/80 p-3 text-xs text-rose-800">
              {details}
            </pre>
          )}
        </div>
      </div>
    </motion.div>
  );
}

