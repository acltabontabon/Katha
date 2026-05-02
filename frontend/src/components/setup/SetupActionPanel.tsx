import { Loader2 } from "lucide-react";
import { KathaArchiveDivider } from "../KathaArchiveDivider";

type Props = {
  primaryLabel: string;
  primaryAction: () => void;
  primaryDisabled?: boolean;
  primaryLoading?: boolean;
  secondaryLabel?: string;
  secondaryAction?: () => void;
  secondaryDisabled?: boolean;
};

export function SetupActionPanel({
  primaryLabel,
  primaryAction,
  primaryDisabled,
  primaryLoading,
  secondaryLabel,
  secondaryAction,
  secondaryDisabled,
}: Props) {
  return (
    <div className="bg-parchment-50/95">
      <KathaArchiveDivider variant="compact" />
      <div className="flex flex-wrap items-center gap-2 pt-3">
      <button
        type="button"
        onClick={primaryAction}
        disabled={primaryDisabled}
        className="inline-flex items-center justify-center gap-2 rounded-2xl bg-accent-600 px-4 py-2.5 text-sm font-semibold text-white shadow-paper disabled:opacity-60"
      >
        {primaryLoading ? (
          <Loader2 className="h-4 w-4 shrink-0 animate-spin text-white" aria-hidden />
        ) : null}
        {primaryLabel}
      </button>
      {secondaryLabel && secondaryAction && (
        <button
          type="button"
          onClick={secondaryAction}
          disabled={secondaryDisabled}
          className="inline-flex items-center rounded-2xl border border-parchment-200 bg-parchment-50 px-4 py-2.5 text-sm font-medium text-ink-700 shadow-sm disabled:opacity-60"
        >
          {secondaryLabel}
        </button>
      )}
      </div>
    </div>
  );
}
