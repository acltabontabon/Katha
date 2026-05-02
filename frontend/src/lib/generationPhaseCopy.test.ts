import { describe, expect, it } from "vitest";
import {
  effectiveTimePhase,
  generationProgressBarPercent,
  isWriterPipelineUnlocked,
  resolveDisplayPhase,
  stageFloorPhase,
  timePhaseFromElapsedMs,
} from "./generationPhaseCopy";
import type { GenerationProgress } from "../types";

function p(over: Partial<GenerationProgress>): GenerationProgress {
  return {
    stage: "starting",
    label: "",
    progress: 0,
    ...over,
  };
}

describe("timePhaseFromElapsedMs", () => {
  it("steps at 0 / 2 / 5 / 9 / 13s", () => {
    expect(timePhaseFromElapsedMs(0)).toBe(0);
    expect(timePhaseFromElapsedMs(1999)).toBe(0);
    expect(timePhaseFromElapsedMs(2000)).toBe(1);
    expect(timePhaseFromElapsedMs(4999)).toBe(1);
    expect(timePhaseFromElapsedMs(5000)).toBe(2);
    expect(timePhaseFromElapsedMs(8999)).toBe(2);
    expect(timePhaseFromElapsedMs(9000)).toBe(3);
    expect(timePhaseFromElapsedMs(12999)).toBe(3);
    expect(timePhaseFromElapsedMs(13000)).toBe(4);
  });
});

describe("effectiveTimePhase", () => {
  it("caps at phase 1 until writer pipeline is unlocked", () => {
    expect(effectiveTimePhase(10000, false)).toBe(1);
    expect(effectiveTimePhase(10000, true)).toBe(3);
  });
});

describe("stageFloorPhase", () => {
  it("maps known stages", () => {
    expect(stageFloorPhase(p({ stage: "fetching_source", progress: 4 }))).toBe(0);
    expect(stageFloorPhase(p({ stage: "curating_evidence", progress: 21 }))).toBe(0);
    expect(stageFloorPhase(p({ stage: "curating_evidence", progress: 22 }))).toBe(1);
    expect(stageFloorPhase(p({ stage: "material_prep", progress: 30 }))).toBe(1);
    expect(stageFloorPhase(p({ stage: "prompt_build" }))).toBe(2);
    expect(stageFloorPhase(p({ stage: "generation" }))).toBe(2);
    expect(stageFloorPhase(p({ stage: "repair:json" }))).toBe(2);
    expect(stageFloorPhase(p({ stage: "validation" }))).toBe(3);
    expect(stageFloorPhase(p({ stage: "saving", progress: 92 }))).toBe(4);
  });
});

describe("resolveDisplayPhase", () => {
  it("uses max of stage floor and time floor", () => {
    const at10sFetch = resolveDisplayPhase(p({ stage: "fetching_source", progress: 4 }), 10_000);
    expect(at10sFetch).toBe(1);
    const at10sGen = resolveDisplayPhase(p({ stage: "generation", progress: 30 }), 10_000);
    expect(at10sGen).toBe(3);
  });
});

describe("isWriterPipelineUnlocked", () => {
  it("unlocks at progress 18 or writer stages", () => {
    expect(isWriterPipelineUnlocked("fetching_source", 4)).toBe(false);
    expect(isWriterPipelineUnlocked("curating_evidence", 18)).toBe(true);
    expect(isWriterPipelineUnlocked("material_prep", 0)).toBe(true);
  });
});

describe("generationProgressBarPercent", () => {
  it("uses the higher of backend percent and phase floor", () => {
    expect(generationProgressBarPercent(0, 0)).toBe(6);
    expect(generationProgressBarPercent(0, 2)).toBe(46);
    expect(generationProgressBarPercent(50, 1)).toBe(50);
    expect(generationProgressBarPercent(95, 0)).toBe(95);
  });
});
