import { stripTrailingEllipsis } from "../lib/loadingTitleSanitize";

type Props = {
  titleText: string;
  /** Appends stepped CSS ellipsis; adds `loading-title` for baseline layout. */
  animatedEllipsis?: boolean;
  className?: string;
};

/**
 * Loading headline: sanitized text + optional animated ellipsis (never on body copy).
 */
export function LoadingTitle({ titleText, animatedEllipsis = false, className = "" }: Props) {
  const text = stripTrailingEllipsis(titleText);
  const mergedClass = [animatedEllipsis ? "loading-title" : "", className].filter(Boolean).join(" ");

  return (
    <p className={mergedClass}>
      {text}
      {animatedEllipsis ? <span className="ellipsis" aria-hidden="true" /> : null}
    </p>
  );
}
