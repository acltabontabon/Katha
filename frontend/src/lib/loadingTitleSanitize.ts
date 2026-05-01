/** Remove trailing ASCII periods and ellipsis character so UI can own animated dots. */
export function stripTrailingEllipsis(titleText: string): string {
  return titleText.replace(/[.\u2026]+$/g, "");
}
