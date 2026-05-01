/** Coarse buckets aligned with UI progress thresholds (0–25, 25–50, …). */
export type GenerationMessageBucket = 0 | 1 | 2 | 3 | 4;

export function messageBucketFromPercent(progressPct: number): GenerationMessageBucket {
  const p = Math.min(100, Math.max(0, progressPct));
  if (p >= 95) return 4;
  if (p >= 75) return 3;
  if (p >= 50) return 2;
  if (p >= 25) return 1;
  return 0;
}

export const GENERATION_LOADING_MESSAGES: Record<
  GenerationMessageBucket,
  { header: string; body: string }
> = {
  0: {
    header: "Reading your recent work",
    body: "Looking through what you've been building.",
  },
  1: {
    header: "Finding the moments that matter",
    body: "Picking out the changes worth telling.",
  },
  2: {
    header: "Shaping your chapter",
    body: "Turning your work into something readable.",
  },
  3: {
    header: "Bringing the story together",
    body: "Smoothing the flow and filling the gaps.",
  },
  4: {
    header: "Almost ready",
    body: "Putting the final touches in place.",
  },
};
