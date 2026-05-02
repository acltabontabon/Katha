import { describe, expect, it } from "vitest";
import type { KathaEntry } from "../types";
import {
  FIELD_NOTE_MAX_MS,
  buildFallbackInterpretation,
  buildFragmentsGatheredLine,
  buildNaturalSourceLine,
  countStrongFragmentGroups,
  deriveWritingMode,
  resolveNoticeInterpretation,
  validateInterpretation,
  threadLabelLooksLikeCatalog,
} from "./postStory";

function entry(over: Partial<KathaEntry> & { range?: Partial<KathaEntry["range"]> } = {}): KathaEntry {
  const base: KathaEntry = {
    id: "1",
    createdAt: "2026-01-01T00:00:00Z",
    range: {
      preset: "weekly",
      from: "2026-01-01T00:00:00Z",
      to: "2026-01-07T00:00:00Z",
      label: "Past week",
    },
    source: { provider: "github", mainSources: 2, smallerTouches: 0, scannedSources: 2 },
    chapter: {
      number: 1,
      title: "Evening wiring",
      openingLine: "I stayed with the bootstrap flow until it felt honest.",
      body: ["Tuned the wizard copy.", "Pushed a small GitHub touch."],
      closingLine: null,
      tags: ["local", "touch"],
    },
    material: {
      fragments: [
        { source: "me/katha", label: "katha", details: ["Ollama bootstrapper", "setup wizard"] },
        { source: "me/other", label: "other", details: ["GitHub integration", "CI checks"] },
      ],
      thread: { label: "Trust at first run", summary: "The desk kept returning to first-run trust." },
    },
    generation: { provider: "ollama", modelName: "qwen" },
  };
  const range = { ...base.range, ...(over.range ?? {}) };
  return {
    ...base,
    ...over,
    range,
    chapter: over.chapter ?? base.chapter,
    material: over.material ?? base.material,
    source: over.source ?? base.source,
    generation: over.generation ?? base.generation,
  };
}

describe("deriveWritingMode", () => {
  it("maps presets like Go WritingModeForChapterPrompt", () => {
    expect(deriveWritingMode(entry({ range: { preset: "monthly", from: "a", to: "b" } }))).toBe("monthly_arc");
    expect(deriveWritingMode(entry({ range: { preset: "ytd", from: "a", to: "b" } }))).toBe("year_to_date");
    expect(deriveWritingMode(entry({ range: { preset: "weekly", from: "a", to: "b" } }))).toBe("chapter");
  });

  it("treats custom span at 72h as field_note", () => {
    const from = "2026-01-01T00:00:00Z";
    const to = new Date(Date.parse(from) + FIELD_NOTE_MAX_MS).toISOString();
    expect(deriveWritingMode(entry({ range: { preset: "custom", from, to } }))).toBe("field_note");
  });

  it("treats custom span just over 72h as chapter", () => {
    const from = "2026-01-01T00:00:00Z";
    const to = new Date(Date.parse(from) + FIELD_NOTE_MAX_MS + 1000).toISOString();
    expect(deriveWritingMode(entry({ range: { preset: "custom", from, to } }))).toBe("chapter");
  });
});

describe("validateInterpretation", () => {
  it("rejects truncated stems", () => {
    const e = entry();
    expect(validateInterpretation(e, "The Katha app's bootstr, I kept adjusting.")).toBe(false);
  });

  it("rejects catalog-style middle-dot stacks", () => {
    const e = entry();
    expect(
      validateInterpretation(
        e,
        "Core Katha App · Bootstrapper For Ollama · Setup Wizard · GitHub Integration.",
      ),
    ).toBe(false);
  });

  it("rejects placeholder thread copy", () => {
    const e = entry();
    expect(validateInterpretation(e, "These slips are factual; your generated thread replaces this block.")).toBe(
      false,
    );
  });

  it("rejects overlap with main chapter", () => {
    const e = entry();
    const s =
      "I stayed with the bootstrap flow until it felt honest. Tuned the wizard copy and pushed a small GitHub touch.";
    expect(validateInterpretation(e, s)).toBe(false);
  });

  it("accepts a concrete 1–2 sentence interpretation", () => {
    const e = entry();
    expect(validateInterpretation(e, "The desk kept returning to first-run trust.")).toBe(true);
  });

  it("rejects wrong sentence boundaries", () => {
    const e = entry();
    expect(validateInterpretation(e, "the desk kept returning")).toBe(false);
    expect(validateInterpretation(e, "The desk kept returning")).toBe(false);
  });
});

describe("threadLabelLooksLikeCatalog", () => {
  it("detects stacked title-case labels", () => {
    expect(threadLabelLooksLikeCatalog("Core Katha App · Bootstrapper For Ollama · Setup Wizard")).toBe(true);
  });
});

describe("buildFallbackInterpretation", () => {
  it("builds a sentence when two strong groups exist", () => {
    const t = buildFallbackInterpretation(entry());
    expect(t).toContain("The work kept circling around");
    expect(t).toMatch(/ollama bootstrapper|katha/i);
  });

  it("returns null when material is too thin", () => {
    const thin = entry({
      material: {
        fragments: [{ source: "a/b", label: "b", details: ["x"] }],
        thread: { label: "x", summary: "Bad." },
      },
    });
    expect(buildFallbackInterpretation(thin)).toBeNull();
  });
});

describe("resolveNoticeInterpretation", () => {
  it("uses primary summary when valid", () => {
    const r = resolveNoticeInterpretation(entry());
    expect(r.usedFallback).toBe(false);
    expect(r.text).toBe("The desk kept returning to first-run trust.");
  });

  it("falls back when summary is corrupt", () => {
    const r = resolveNoticeInterpretation(
      entry({
        material: {
          fragments: entry().material.fragments,
          thread: { label: "x", summary: "The Katha app's bootstr, I kept adjusting." },
        },
      }),
    );
    expect(r.text).toBeTruthy();
    expect(r?.text?.startsWith("The work kept circling around")).toBe(true);
  });
});

describe("humanize / sources via buildNaturalSourceLine", () => {
  it("formats a quiet sources line", () => {
    const line = buildNaturalSourceLine(entry());
    expect(line).toMatch(/^Sources: /);
    expect(line).toContain("Ollama bootstrapper");
    expect(line).toContain("GitHub integration");
  });

  it("builds gathered fragments sentence", () => {
    const g = buildFragmentsGatheredLine(entry());
    expect(g?.startsWith("Fragments gathered from ")).toBe(true);
  });
});

describe("countStrongFragmentGroups", () => {
  it("counts groups with 2–4 word details", () => {
    expect(countStrongFragmentGroups(entry())).toBe(2);
  });
});
