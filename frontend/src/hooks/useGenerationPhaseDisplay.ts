import { useEffect, useMemo, useRef, useState } from "react";
import {
  completedPhaseTitles,
  deriveGenerationCopyProfile,
  phaseCopyAt,
  resolveDisplayPhase,
} from "../lib/generationPhaseCopy";
import type { GenerationProgress, RangePreset } from "../types";

export type GenerationPhaseDisplay = {
  phaseIndex: number;
  title: string;
  subtext: string;
  completedTitles: string[];
};

type Args = {
  /** True while this surface should animate generation phases (e.g. `loading`). */
  active: boolean;
  preset: RangePreset;
  customFrom: string;
  customTo: string;
  progress: GenerationProgress | null;
};

export function useGenerationPhaseDisplay({
  active,
  preset,
  customFrom,
  customTo,
  progress,
}: Args): GenerationPhaseDisplay {
  const startedAtRef = useRef<number | null>(null);
  const [tick, setTick] = useState(0);

  useEffect(() => {
    if (!active) {
      startedAtRef.current = null;
      return;
    }
    startedAtRef.current = Date.now();
    const id = window.setInterval(() => setTick((n) => n + 1), 1000);
    return () => {
      window.clearInterval(id);
    };
  }, [active]);

  const profile = useMemo(
    () => deriveGenerationCopyProfile(preset, customFrom, customTo),
    [preset, customFrom, customTo],
  );

  const phaseIndex = useMemo(() => {
    const elapsedMs =
      startedAtRef.current != null ? Math.max(0, Date.now() - startedAtRef.current) : 0;
    return resolveDisplayPhase(progress, elapsedMs);
  }, [progress, tick]);

  const { title, subtext } = useMemo(() => phaseCopyAt(profile, phaseIndex), [profile, phaseIndex]);

  const completedTitles = useMemo(
    () => completedPhaseTitles(profile, phaseIndex),
    [profile, phaseIndex],
  );

  return { phaseIndex, title, subtext, completedTitles };
}
