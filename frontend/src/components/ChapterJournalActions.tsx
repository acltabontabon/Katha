type Props = {
  loading: boolean;
  onCopy: () => void;
  onExport: () => void;
  onToggleRaw: () => void;
  rawOpen: boolean;
  onToggleFocus: () => void;
  focusMode: boolean;
  onRegenerate: () => void;
  onOpenPastChapters?: () => void;
  showPastChaptersLink?: boolean;
};

const item =
  "border-0 bg-transparent p-0 font-sans text-[11px] font-medium text-ink-500/90 underline decoration-parchment-300/80 underline-offset-[3px] transition-colors duration-150 hover:text-ink-700 hover:decoration-parchment-400/70 disabled:cursor-not-allowed disabled:opacity-45";

export function ChapterJournalActions({
  loading,
  onCopy,
  onExport,
  onToggleRaw,
  rawOpen,
  onToggleFocus,
  focusMode,
  onRegenerate,
  onOpenPastChapters,
  showPastChaptersLink = false,
}: Props) {
  return (
    <div className="mt-5 flex flex-wrap items-center justify-center gap-x-1 gap-y-1 font-sans text-[11px] text-ink-400/95">
      <button type="button" className={item} onClick={() => void onCopy()}>
        Copy
      </button>
      <span aria-hidden className="select-none text-ink-300/90">
        ·
      </span>
      <button type="button" className={item} onClick={onExport}>
        Export
      </button>
      <span aria-hidden className="select-none text-ink-300/90">
        ·
      </span>
      <button type="button" className={item} onClick={onToggleRaw}>
        {rawOpen ? "Close evidence" : "Evidence"}
      </button>
      <span aria-hidden className="select-none text-ink-300/90">
        ·
      </span>
      <button type="button" className={item} onClick={onToggleFocus}>
        {focusMode ? "Exit focus" : "Focus"}
      </button>
      <span aria-hidden className="select-none text-ink-300/90">
        ·
      </span>
      <button type="button" className={item} onClick={onRegenerate} disabled={loading}>
        Regenerate
      </button>
      {showPastChaptersLink && onOpenPastChapters ? (
        <>
          <span aria-hidden className="select-none text-ink-300/90">
            ·
          </span>
          <button type="button" className={item} onClick={onOpenPastChapters}>
            Reading history
          </button>
        </>
      ) : null}
    </div>
  );
}
