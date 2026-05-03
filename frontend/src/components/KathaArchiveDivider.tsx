type Props = {
  className?: string;
  /** default: chapter / section rhythm; compact: menus, drawers, tight stacks */
  variant?: "default" | "compact";
};

/**
 * Horizontal rule with center ellipsis—muted taupe/copper, fades at the outer ends.
 */
export function KathaArchiveDivider({ className = "", variant = "default" }: Props) {
  const isCompact = variant === "compact";
  const rowGap = isCompact ? "gap-3" : "gap-4 sm:gap-5";
  const lineH = isCompact ? "h-px" : "h-[1.5px]";
  const mid = isCompact ? "via-parchment-300/80" : "via-parchment-300/[0.92]";
  const end = isCompact ? "to-parchment-300/50" : "to-parchment-300/60";
  const lineL = `${lineH} min-w-0 w-full rounded-full bg-gradient-to-r from-transparent ${mid} ${end}`;
  const lineR = `${lineH} min-w-0 w-full rounded-full bg-gradient-to-l from-transparent ${mid} ${end}`;
  const dot = isCompact ? "h-1 w-1" : "h-1.5 w-1.5 sm:h-[5px] sm:w-[5px]";
  const dotGap = isCompact ? "gap-1" : "gap-1.5";

  return (
    <div className={`w-full select-none ${className}`.trim()} aria-hidden>
      <div
        className={`grid w-full grid-cols-[minmax(0,1fr)_auto_minmax(0,1fr)] items-center ${rowGap}`}
      >
        <div className={lineL} />
        <div className={`flex shrink-0 items-center justify-center ${dotGap}`}>
          <span className={`${dot} rounded-full bg-accent-600/50`} />
          <span className={`${dot} rounded-full bg-accent-600/45`} />
          <span className={`${dot} rounded-full bg-accent-600/50`} />
        </div>
        <div className={lineR} />
      </div>
    </div>
  );
}
