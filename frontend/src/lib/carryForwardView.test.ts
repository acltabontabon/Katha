import { describe, expect, it } from "vitest";
import type { KathaEntry } from "../types";
import { fixCarryForwardIdentifiers, resolveCarryForwardView, trimSummaryCaveats } from "./carryForwardView";

function baseEntry(cf: NonNullable<KathaEntry["chapter"]["carryForward"]>): KathaEntry {
  return {
    id: "1",
    createdAt: "2026-01-01T00:00:00Z",
    range: { preset: "weekly", from: "2026-01-01T00:00:00Z", to: "2026-01-07T00:00:00Z" },
    source: { provider: "github", mainSources: 1, smallerTouches: 0, scannedSources: 1 },
    chapter: {
      number: 1,
      title: "Week of wiring",
      openingLine: "I kept at the bootstrap path.",
      body: [
        "Paragraph one with enough words about the api service here.",
        "Second paragraph about the same api service continues here.",
      ],
      closingLine: null,
      tags: ["api", "bootstrap"],
      carryForward: cf,
    },
    material: { fragments: [], thread: { label: "x", summary: "y" } },
    generation: { provider: "ollama", modelName: "m" },
  };
}

describe("trimSummaryCaveats", () => {
  it("removes a trailing caveat sentence", () => {
    expect(trimSummaryCaveats("I tightened the API. Some pieces still felt preparatory.")).toBe(
      "I tightened the API.",
    );
  });
});

describe("fixCarryForwardIdentifiers", () => {
  it("fixes spaced mangled type names without rewriting prose", () => {
    expect(fixCarryForwardIdentifiers("Writingtone Type in the tree")).toBe("WritingToneType in the tree");
    expect(fixCarryForwardIdentifiers("timerangetabs cleanup")).toBe("TimeRangeTabs cleanup");
  });
});

describe("resolveCarryForwardView", () => {
  it("hides field_note takeaway when it overlaps next thread", () => {
    const cf = {
      summary: "I focused on the API bootstrap and kept changes reviewable.",
      talkingPoints: [],
      evidence: [{ label: "api bootstrap", items: ["bootstrap path"] }],
      takeaway: "Next I want to tighten error surfaces on the same routes before expanding scope.",
      nextThread: "Next I want to tighten error surfaces on the same routes before expanding scope.",
    };
    const from = "2026-01-01T00:00:00Z";
    const to = new Date(Date.parse(from) + 72 * 60 * 60 * 1000).toISOString();
    const e = baseEntry(cf);
    e.range = { preset: "custom", from, to };
    const v = resolveCarryForwardView(e, "field_note");
    expect(v?.takeaway).toBeNull();
    expect(v?.nextThread).toBeTruthy();
  });

  it("hides takeaway when it largely repeats summary", () => {
    const s = "I focused on the API bootstrap and kept changes reviewable.";
    const cf = {
      summary: s,
      talkingPoints: [
        "I tightened the api bootstrap so first runs felt calmer and easier to review with clearer breadcrumbs in the repo.",
      ],
      evidence: [{ label: "api bootstrap", items: ["bootstrap path"] }],
      takeaway: s.replace(/\.$/, "") + ".",
      nextThread: "Next I want to tighten error surfaces on the same routes before expanding scope.",
    };
    const v = resolveCarryForwardView(baseEntry(cf), "chapter");
    expect(v?.takeaway).toBeNull();
  });

  it("still resolves talkingPoints for hidden storage (not asserted in UI)", () => {
    const cf = {
      summary: "I focused on the API bootstrap and kept changes reviewable.",
      talkingPoints: ["I reworked the Ollama bootstrap path so the setup wizard stayed calmer through edge cases."],
      evidence: [{ label: "api bootstrap", items: ["bootstrap path"] }],
      takeaway: "",
      nextThread: "",
    };
    const v = resolveCarryForwardView(baseEntry(cf), "chapter");
    expect(v?.talkingPoints.length).toBeGreaterThanOrEqual(1);
  });

  it("trims caveat sentences from summary", () => {
    const cf = {
      summary: "I focused on the API bootstrap. Some pieces still felt preparatory.",
      talkingPoints: [],
      evidence: [],
      takeaway: "",
      nextThread: "",
    };
    const v = resolveCarryForwardView(baseEntry(cf), "chapter");
    expect(v?.summary).toBe("I focused on the API bootstrap.");
  });

  it("drops malformed evidence label groups", () => {
    const cf = {
      summary: "I focused on the API bootstrap and kept changes reviewable.",
      talkingPoints: [],
      evidence: [{ label: "Team service-based", items: ["rate limiting"] }],
      takeaway: "",
      nextThread: "",
    };
    const v = resolveCarryForwardView(baseEntry(cf), "chapter");
    expect(v?.evidence).toEqual([]);
  });

  it("drops verb-led or overlong evidence items", () => {
    const cf = {
      summary: "I focused on the API bootstrap and kept changes reviewable.",
      talkingPoints: [],
      evidence: [
        {
          label: "graph view modes",
          items: ["Added new modes to the graph view", "dependency alignment"],
        },
      ],
      takeaway: "",
      nextThread: "",
    };
    const v = resolveCarryForwardView(baseEntry(cf), "chapter");
    expect(v?.evidence).toEqual([{ label: "graph view modes", items: ["dependency alignment"] }]);
  });

  it("hides vague nextThread", () => {
    const cf = {
      summary: "I focused on the API bootstrap and kept changes reviewable.",
      talkingPoints: [],
      evidence: [{ label: "rate limits", items: ["public api routes"] }],
      takeaway: "",
      nextThread: "Plan local enhancements next week across the whole stack here.",
    };
    const v = resolveCarryForwardView(baseEntry(cf), "chapter");
    expect(v?.nextThread).toBeNull();
  });
});
