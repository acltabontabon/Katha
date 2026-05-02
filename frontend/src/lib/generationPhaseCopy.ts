import type { GenerationProgress, RangePreset } from "../types";

/** UI copy profile for generation loading (not identical to post-story writing mode). */
export type GenerationCopyProfile = "default" | "monthly_arc" | "year_to_date";

export type GenerationPhaseRow = { title: string; subtext: string };

const WRITER_STAGES = new Set([
  "material_prep",
  "prompt_build",
  "generation",
  "validation",
  "saving",
  "save_failed",
  "unloading",
  "complete",
]);

function isRepairStage(stage: string): boolean {
  return stage.startsWith("repair:");
}

/** First span where timed phases may go beyond “gathering / early thread” (avoids copy ahead of fetch). */
export function isWriterPipelineUnlocked(stage: string, progress: number): boolean {
  if (typeof progress === "number" && Number.isFinite(progress) && progress >= 18) {
    return true;
  }
  if (WRITER_STAGES.has(stage) || isRepairStage(stage)) {
    return true;
  }
  return false;
}

export function deriveGenerationCopyProfile(
  preset: RangePreset,
  _customFrom: string,
  _customTo: string,
): GenerationCopyProfile {
  if (preset === "ytd") return "year_to_date";
  if (preset === "monthly") return "monthly_arc";
  return "default";
}

const PHASES_DEFAULT: readonly GenerationPhaseRow[] = [
  {
    title: "Gathering the fragments",
    subtext: "Dragging the useful bits out before the commit messages start pretending they had a plan.",
  },
  {
    title: "Finding the thread",
    subtext: "Separating the actual story from the normal dev chaos and emotional support TODOs.",
  },
  {
    title: "Shaping the chapter",
    subtext: "Making this look coherent, which is brave considering the evidence.",
  },
  {
    title: "Reading it back",
    subtext: "Checking that Katha did not turn a small cleanup into an origin story.",
  },
  {
    title: "Placing it in your archive",
    subtext: "Saving this before future you confidently misremembers what happened.",
  },
] as const;

const PHASES_YEAR: readonly GenerationPhaseRow[] = [
  {
    title: "Gathering the year so far",
    subtext: "Digging through the year without letting every tiny commit testify in court.",
  },
  {
    title: "Finding the main arcs",
    subtext: "Trying to figure out which chaos was a theme and which chaos was just Tuesday.",
  },
  {
    title: "Shaping the chapter",
    subtext: "Turning the strongest threads into a story instead of a year-long incident report.",
  },
  {
    title: "Reading it back",
    subtext: "Checking that the chapter did not grow a fake promotion arc while nobody was looking.",
  },
  {
    title: "Placing it in your archive",
    subtext: "Saving it for future you, because your brain already rage-quit February.",
  },
] as const;

const PHASES_MONTHLY: readonly GenerationPhaseRow[] = [
  {
    title: "Gathering the month",
    subtext: "Pulling out the useful parts before every tiny commit demands screen time.",
  },
  {
    title: "Finding the thread",
    subtext: "Separating actual patterns from the random nonsense wearing a productivity hat.",
  },
  {
    title: "Shaping the chapter",
    subtext: "Making the month sound coherent, which is generous given the evidence.",
  },
  {
    title: "Reading it back",
    subtext: "Checking that Katha did not turn a normal work month into a prestige drama.",
  },
  {
    title: "Placing it in your archive",
    subtext: "Saving this before future you reduces the whole month to “I think I was busy.”",
  },
] as const;

export function phasesForProfile(profile: GenerationCopyProfile): readonly GenerationPhaseRow[] {
  switch (profile) {
    case "year_to_date":
      return PHASES_YEAR;
    case "monthly_arc":
      return PHASES_MONTHLY;
    default:
      return PHASES_DEFAULT;
  }
}

/** Raw time-based phase from generation start (0–4 at 0s / 2s / 5s / 9s / 13s+). */
export function timePhaseFromElapsedMs(elapsedMs: number): number {
  if (elapsedMs < 2000) return 0;
  if (elapsedMs < 5000) return 1;
  if (elapsedMs < 9000) return 2;
  if (elapsedMs < 13000) return 3;
  return 4;
}

/**
 * Until the writer pipeline has started, cap the time-driven phase at 1 so we do not
 * outpace “gathering” while still fetching from the source.
 */
export function effectiveTimePhase(elapsedMs: number, writerUnlocked: boolean): number {
  const raw = timePhaseFromElapsedMs(elapsedMs);
  if (!writerUnlocked) return Math.min(1, raw);
  return raw;
}

export function stageFloorPhase(progress: GenerationProgress | null): number {
  const stage = (progress?.stage ?? "").trim();
  const pct =
    typeof progress?.progress === "number" && Number.isFinite(progress.progress)
      ? progress.progress
      : 0;

  if (stage === "failed") return 4;

  if (
    stage === "starting" ||
    stage === "unknown" ||
    stage === "" ||
    stage === "fetching_github" ||
    stage === "fetching_source"
  ) {
    return 0;
  }

  if (stage === "curating_evidence") {
    return pct >= 22 ? 1 : 0;
  }

  if (stage === "material_prep") return 1;
  if (stage === "prompt_build") return 2;
  if (stage === "generation" || isRepairStage(stage)) return 2;
  if (stage === "validation") return 3;
  if (
    stage === "saving" ||
    stage === "save_failed" ||
    stage === "unloading" ||
    stage === "complete"
  ) {
    return 4;
  }

  return 0;
}

/** Coarse UI phase: never regresses; time keeps copy moving during long model work. */
export function resolveDisplayPhase(
  progress: GenerationProgress | null,
  elapsedMs: number,
): number {
  const stage = (progress?.stage ?? "").trim();
  const pct =
    typeof progress?.progress === "number" && Number.isFinite(progress.progress)
      ? progress.progress
      : 0;
  const writerUnlocked = isWriterPipelineUnlocked(stage, pct);
  const fromStage = stageFloorPhase(progress);
  const fromTime = effectiveTimePhase(elapsedMs, writerUnlocked);
  return Math.min(4, Math.max(fromStage, fromTime));
}

// Monotonic bar width floors per narrative phase (0–4). Backend often omits or zeros `progress`;
// combining with the same phase index as the timed label keeps the bar advancing with the copy.
const generationPhaseBarFloors = [6, 24, 46, 68, 90] as const;

/** Bar percent: at least the phase floor, never less than backend-reported progress. */
export function generationProgressBarPercent(backendProgress: number, phaseIndex: number): number {
  const i = Math.min(generationPhaseBarFloors.length - 1, Math.max(0, phaseIndex));
  const floor = generationPhaseBarFloors[i]!;
  const b =
    typeof backendProgress === "number" && Number.isFinite(backendProgress) ? backendProgress : 0;
  return Math.min(100, Math.max(0, Math.max(b, floor)));
}

export function phaseCopyAt(profile: GenerationCopyProfile, phaseIndex: number): GenerationPhaseRow {
  const rows = phasesForProfile(profile);
  const i = Math.min(rows.length - 1, Math.max(0, phaseIndex));
  return rows[i]!;
}

export function completedPhaseTitles(profile: GenerationCopyProfile, currentPhase: number): string[] {
  const rows = phasesForProfile(profile);
  const end = Math.min(currentPhase, rows.length);
  const out: string[] = [];
  for (let i = 0; i < end; i++) {
    out.push(rows[i]!.title);
  }
  return out;
}
