type Props = {
  primaryLabel: string;
  primaryAction: () => void;
  primaryDisabled?: boolean;
  secondaryLabel?: string;
  secondaryAction?: () => void;
  secondaryDisabled?: boolean;
};

export function SetupActionPanel({
  primaryLabel,
  primaryAction,
  primaryDisabled,
  secondaryLabel,
  secondaryAction,
  secondaryDisabled,
}: Props) {
  return (
    <div className="sticky bottom-0 flex flex-wrap items-center gap-2 border-t border-parchment-200/70 bg-parchment-50/95 pt-3">
      <button
        type="button"
        onClick={primaryAction}
        disabled={primaryDisabled}
        className="inline-flex items-center rounded-2xl bg-accent-600 px-4 py-2.5 text-sm font-semibold text-white shadow-paper disabled:opacity-60"
      >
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
  );
}
