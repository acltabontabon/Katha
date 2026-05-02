import type { KathaEntry } from "../types";

export function entrySourcesCount(entry: KathaEntry): number {
  return entry.source.scannedSources;
}

export function sourcesTouchedMetadata(entry: KathaEntry): { label: string; value: string } {
  const s = entry.source;
  return {
    label: "Sources touched",
    value: `${s.mainSources} main · ${s.smallerTouches} smaller`,
  };
}

export function activitySourcesCountsLine(_entry: KathaEntry): string {
  return sourcesTouchedMetadata(_entry).value;
}
