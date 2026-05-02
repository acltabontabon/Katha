import { describe, expect, it } from "vitest";
import type { KathaEntry } from "../types";
import { fixCarryForwardIdentifiers, resolvePostMemoryView, trimSummaryCaveats } from "./carryForwardView";

function baseEntry(cf: NonNullable<KathaEntry["chapter"]["carryForward"]>): KathaEntry {
  return {
    id: "1",
    createdAt: "",
    range: { preset: "weekly", from: "2026-01-01", to: "2026-01-08", label: "" },
    source: { provider: "github", mainSources: 1, smallerTouches: 0, scannedSources: 1 },
    chapter: {
      number: 1,
      title: "Shipping careful rate limits",
      openingLine: "I spent this stretch tightening edges on our public API.",
      body: [
        "First paragraph about public api and rate limits with enough sentences here. Second sentence stays concrete about endpoints.",
        "Third paragraph about patterns on the public api here. Fourth sentence ties back to rate limiting polish.",
      ],
      closingLine: null,
      tags: ["rate limits", "public api"],
      carryForward: cf,
    },
    material: { fragments: [], thread: { label: "", summary: "" } },
    generation: { provider: "ollama", modelName: "m", tone: "reflective" },
  };
}

function fieldNoteEntry(cf: NonNullable<KathaEntry["chapter"]["carryForward"]>): KathaEntry {
  const e = baseEntry(cf);
  e.range = { preset: "custom", from: "2026-01-01T00:00:00Z", to: "2026-01-02T00:00:00Z", label: "" };
  return e;
}

describe("fixCarryForwardIdentifiers", () => {
  it("fixes common mangled identifiers", () => {
    expect(fixCarryForwardIdentifiers("Writingtone Type in the tree")).toBe("WritingToneType in the tree");
    expect(fixCarryForwardIdentifiers("timerangetabs cleanup")).toBe("TimeRangeTabs cleanup");
  });
});

describe("trimSummaryCaveats", () => {
  it("drops caveat sentence", () => {
    expect(trimSummaryCaveats("Good work. Some pieces still felt preparatory.")).toBe("Good work.");
  });
});

describe("resolvePostMemoryView", () => {
  it("resolves field_note takeaway and keepGoingWith", () => {
    const cf = {
      version: 2 as const,
      takeaway: "The public API edge stayed calmer under bursts this week.",
      keepGoingWith: ["rate limiting polish", "public api review thread"],
    };
    const v = resolvePostMemoryView(fieldNoteEntry(cf), "field_note");
    expect(v?.kind).toBe("field_note");
    if (v?.kind === "field_note") {
      expect(v.takeaway).toContain("public API");
      expect(v.keepGoingWith.length).toBe(2);
    }
  });

  it("returns null for legacy v1 carryForward", () => {
    const cf = { summary: "Legacy summary only." } as NonNullable<KathaEntry["chapter"]["carryForward"]>;
    const v = resolvePostMemoryView(baseEntry(cf), "chapter");
    expect(v).toBeNull();
  });

  it("resolves chapter mode three prose fields", () => {
    const cf = {
      version: 2 as const,
      whatMovedForward:
        "I tightened rate limits on the public API and kept the changes reviewable for bursts on the api.",
      whyItMattered: "The public api mattered because callers feel surprise before they feel malice on rate limits.",
      whatToContinue: "I want to line up the same discipline on the internal admin routes after the api rate work.",
    };
    const v = resolvePostMemoryView(baseEntry(cf), "chapter");
    expect(v?.kind).toBe("chapter");
  });

  it("returns null when corporate filler appears in core fields", () => {
    const cf = {
      version: 2 as const,
      whatMovedForward: "We streamlined workflows for robust scalable impact.",
      whyItMattered: "The public api mattered because callers feel surprise before they feel malice on rate limits.",
      whatToContinue: "I want to line up the same discipline on the internal admin routes after the api rate work.",
    };
    const v = resolvePostMemoryView(baseEntry(cf), "chapter");
    expect(v).toBeNull();
  });

  it("omits whatToContinue when only that field has corporate filler", () => {
    const cf = {
      version: 2 as const,
      whatMovedForward:
        "I tightened rate limits on the public API and kept the changes reviewable for bursts on the api.",
      whyItMattered: "The public api mattered because callers feel surprise before they feel malice on rate limits.",
      whatToContinue: "We enhanced productivity significantly for stakeholders next quarter.",
    };
    const v = resolvePostMemoryView(baseEntry(cf), "chapter");
    expect(v?.kind).toBe("chapter");
    if (v?.kind === "chapter") {
      expect(v.whatToContinue).toBeUndefined();
    }
  });

  it("resolves arc with lines", () => {
    const e = baseEntry({
      version: 2,
      oneSentence: "This month I circled setup and api edges across a few repos.",
      whatMovedForwardLines: [
        "api: rate limiting polish",
        "public api: burst handling",
        "acme service: endpoint rate limits",
      ],
      whatThisSays: "The strongest thread was careful boundary work on the public api I actually touched.",
      whatToContinue: "I want to finish the internal admin route guardrails next on the api.",
    });
    e.range = { preset: "monthly", from: "2026-01-01", to: "2026-01-31", label: "" };
    const v = resolvePostMemoryView(e, "monthly_arc");
    expect(v?.kind).toBe("arc");
    if (v?.kind === "arc") {
      expect(v.lines.length).toBeGreaterThanOrEqual(3);
    }
  });

  it("resolves year_to_date arc with two lines and optional whatThisSays", () => {
    const e = baseEntry({
      version: 2,
      oneSentence: "I spent this stretch tightening edges on our public API.",
      whatMovedForwardLines: [
        "public api rate limiting polish across endpoints.",
        "burst handling on the public api for predictable callers.",
      ],
      whatThisSays: "",
      whatToContinue: "I want to line up the same discipline on the internal admin routes after the api rate work.",
    });
    e.range = { preset: "ytd", from: "2026-01-01", to: "2026-05-01", label: "" };
    const v = resolvePostMemoryView(e, "year_to_date");
    expect(v?.kind).toBe("arc");
    if (v?.kind === "arc") {
      expect(v.lines.length).toBe(2);
      expect(v.whatThisSays).toBeUndefined();
    }
  });
});
