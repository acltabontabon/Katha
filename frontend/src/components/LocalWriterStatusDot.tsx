import { motion } from "framer-motion";
import {
  type LocalWriterStatus,
  statusLabel,
  statusLabelBrief,
} from "../lib/localWriterStatus";

type Props = {
  status: LocalWriterStatus;
  onRetry?: () => void;
  onOpenSetup?: () => void;
  showActions?: boolean;
  className?: string;
  /** Smaller, muted presentation for journal-style footers. */
  quiet?: boolean;
};

const dotColor: Record<LocalWriterStatus, string> = {
  ready: "bg-emerald-600/55",
  server_running_cli_missing: "bg-emerald-600/55",
  checking: "bg-amber-400",
  not_installed: "bg-rose-500",
  not_running: "bg-rose-500",
  endpoint_unreachable: "bg-rose-500",
  model_missing: "bg-rose-500",
  error: "bg-rose-500",
};

const textColor: Record<LocalWriterStatus, string> = {
  ready: "text-ink-600/85",
  server_running_cli_missing: "text-ink-600/85",
  checking: "text-ink-400",
  not_installed: "text-rose-700/80",
  not_running: "text-rose-700/80",
  endpoint_unreachable: "text-rose-700/80",
  model_missing: "text-rose-700/80",
  error: "text-rose-700/80",
};

const dotColorQuiet: Record<LocalWriterStatus, string> = {
  ...dotColor,
  ready: "bg-emerald-800/28",
  server_running_cli_missing: "bg-emerald-800/28",
  checking: "bg-amber-500/40",
};

export function LocalWriterStatusDot({
  status,
  onRetry,
  onOpenSetup,
  showActions = false,
  className = "",
  quiet = false,
}: Props) {
  const label = quiet ? statusLabelBrief(status) : statusLabel(status);
  const colors = quiet ? dotColorQuiet : dotColor;
  const isUnavailable =
    status === "not_installed" ||
    status === "not_running" ||
    status === "endpoint_unreachable" ||
    status === "model_missing" ||
    status === "error";
  const dotSize = quiet ? "h-1 w-1" : "h-1.5 w-1.5";
  const rowTone = quiet && !isUnavailable ? "text-ink-500/70" : textColor[status];
  const labelTextClass = quiet
    ? "text-[10px] font-normal leading-snug"
    : "text-[11px] font-medium leading-tight tracking-tight";

  return (
    <span
      className={`inline-flex items-center ${quiet ? "gap-1.5" : "gap-2"} ${rowTone} ${className}`}
      role="status"
      aria-live="polite"
    >
      {status === "checking" ? (
        <motion.span
          className={`inline-block ${dotSize} shrink-0 rounded-full ${colors[status]}`}
          animate={{ opacity: [0.35, 1, 0.35] }}
          transition={{ duration: 1.4, repeat: Infinity, ease: "easeInOut" }}
        />
      ) : (
        <span className={`inline-block ${dotSize} shrink-0 rounded-full ${colors[status]}`} />
      )}
      <span className={labelTextClass}>{label}</span>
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
