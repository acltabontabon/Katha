import type { ReactNode } from "react";

const KEYWORD_THEMES: Record<string, string[]> = {
  delivery: ["delivery", "delivered", "shipped", "launch", "released"],
  reliability: ["reliability", "stable", "incident", "downtime", "outage"],
  refactor: ["refactor", "cleanup", "debt", "maintainability", "simplified"],
  performance: ["performance", "latency", "faster", "optimize", "throughput"],
};

const MAX_HIGHLIGHTS = 4;

function escapeRegex(value: string): string {
  return value.replace(/[.*+?^${}()|[\]\\]/g, "\\$&");
}

function detectThemeTerms(narrative: string, hintThemes: string[]): string[] {
  const normalizedHints = hintThemes
    .map((term) => term.trim().toLowerCase())
    .filter(Boolean);
  if (normalizedHints.length > 0) {
    return normalizedHints.slice(0, MAX_HIGHLIGHTS);
  }

  const found: string[] = [];
  const lower = narrative.toLowerCase();
  Object.values(KEYWORD_THEMES).forEach((terms) => {
    for (const term of terms) {
      if (lower.includes(term) && !found.includes(term)) {
        found.push(term);
      }
      if (found.length >= MAX_HIGHLIGHTS) return;
    }
  });
  return found.slice(0, MAX_HIGHLIGHTS);
}

export function highlightNarrative(
  narrative: string,
  themeHints: string[],
): ReactNode[] {
  const terms = detectThemeTerms(narrative, themeHints).sort(
    (a, b) => b.length - a.length,
  );
  if (terms.length === 0) return [narrative];

  const pattern = new RegExp(`\\b(${terms.map(escapeRegex).join("|")})\\b`, "gi");
  const result: ReactNode[] = [];
  let lastIndex = 0;

  narrative.replace(pattern, (match, _group, offset: number) => {
    if (offset > lastIndex) {
      result.push(narrative.slice(lastIndex, offset));
    }
    result.push(
      <span
        key={`${match}-${offset}`}
        className="text-ink-800 underline decoration-accent-600/45 underline-offset-[5px] transition-colors"
      >
        {match}
      </span>,
    );
    lastIndex = offset + match.length;
    return match;
  });

  if (lastIndex < narrative.length) {
    result.push(narrative.slice(lastIndex));
  }
  return result;
}
