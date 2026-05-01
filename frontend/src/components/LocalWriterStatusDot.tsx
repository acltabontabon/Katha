import { motion } from "framer-motion";
import {
  type LocalWriterStatus,
  statusLabel,
} from "../lib/localWriterStatus";

type Props = {
  status: LocalWriterStatus;
  onRetry?: () => void;
  onOpenSetup?: () => void;
  showActions?: boolean;
  className?: string;
};

const dotColor: Record<LocalWriterStatus, string> = {
  ready: "bg-emerald-500",
  checking: "bg-amber-400",
  not_running: "bg-rose-500",
  install_needed: "bg-rose-500",
  start_needed: "bg-rose-500",
  model_missing: "bg-rose-500",
  error: "bg-rose-500",
};

const textColor: Record<LocalWriterStatus, string> = {
  ready: "text-ink-500",
  checking: "text-ink-400",
  not_running: "text-rose-700/80",
  install_needed: "text-rose-700/80",
  start_needed: "text-rose-700/80",
  model_missing: "text-rose-700/80",
  error: "text-rose-700/80",
};

export function LocalWriterStatusDot({
  status,
  onRetry,
  onOpenSetup,
  showActions = false,
  className = "",
}: Props) {
  const label = statusLabel(status);
  const isUnavailable =
    status === "not_running" ||
    status === "install_needed" ||
    status === "start_needed" ||
    status === "model_missing" ||
    status === "error";
  return (
    <span
      className={`inline-flex items-center gap-1.5 align-middle ${textColor[status]} ${className}`}
      role="status"
      aria-live="polite"
    >
      <span className="relative inline-flex h-1.5 w-1.5">
        {status === "checking" ? (
          <motion.span
            className={`absolute inline-flex h-full w-full rounded-full ${dotColor[status]}`}
            animate={{ opacity: [0.35, 1, 0.35] }}
            transition={{ duration: 1.4, repeat: Infinity, ease: "easeInOut" }}
          />
        ) : (
          <span
            className={`absolute inline-flex h-full w-full rounded-full ${dotColor[status]}`}
          />
        )}
      </span>
      <span className="text-[11px] font-medium leading-none tracking-tight">
        {label}
      </span>
      {showActions && isUnavailable ? (
        <span className="ml-1 inline-flex items-center gap-1 text-[11px]">
          {onRetry ? (
            <button
              type="button"
              onClick={onRetry}
              className="text-ink-500 underline-offset-2 hover:underline"
            >
              Retry
            </button>
          ) : null}
          {onRetry && onOpenSetup ? (
            <span className="text-ink-300" aria-hidden>
              {"\u00b7"}
            </span>
          ) : null}
          {onOpenSetup ? (
            <button
              type="button"
              onClick={onOpenSetup}
              className="text-ink-500 underline-offset-2 hover:underline"
            >
              Open setup
            </button>
          ) : null}
        </span>
      ) : null}
    </span>
  );
}
