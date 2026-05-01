import type { ChapterSummary } from "../types";

/** +1 = forward (toward an older chapter / lower in newest-first list). */
export type PageTurnDirection = 1 | -1;

/**
 * Maps recent-chapter list order to a page-turn direction.
 * Newest-first: higher index = older. Moving down the list = forward (+1).
 */
export function pageTurnSignBetweenChapters(
  previousId: string,
  nextId: string,
  summariesNewestFirst: ChapterSummary[],
): PageTurnDirection {
  if (previousId === nextId) return 1;
  const idx = (id: string) => summariesNewestFirst.findIndex((s) => s.id === id);
  const a = idx(previousId);
  const b = idx(nextId);
  if (a >= 0 && b >= 0 && a !== b) {
    return b > a ? 1 : -1;
  }
  const row = (id: string) => summariesNewestFirst.find((s) => s.id === id);
  const pr = row(previousId);
  const nr = row(nextId);
  if (pr && nr) {
    const ta = new Date(pr.createdAt).getTime();
    const tb = new Date(nr.createdAt).getTime();
    if (ta !== tb) return tb < ta ? 1 : -1;
  }
  return 1;
}
