import { describe, expect, it } from "vitest";
import { presentEvidenceGroup } from "./StorySections";

describe("presentEvidenceGroup", () => {
  it("moves PascalCase identifiers from label into items and sentence-cases remainder", () => {
    const { displayLabel, displayItems } = presentEvidenceGroup("Unused Components TimeRangeTabs", [
      "checked active use",
      "cleanup candidate",
    ]);
    expect(displayLabel).toBe("Unused components");
    expect(displayItems).toEqual(["checked active use", "cleanup candidate", "TimeRangeTabs"]);
  });

  it("strips trailing Functionality and peels identifiers", () => {
    const { displayLabel, displayItems } = presentEvidenceGroup("Tone Customization Functionality WritingToneType", [
      "code structure review",
      "unused parts",
    ]);
    expect(displayLabel).toBe("Tone customization");
    expect(displayItems).toEqual(["code structure review", "unused parts", "WritingToneType"]);
  });

  it("does not duplicate items already listing the identifier", () => {
    const { displayLabel, displayItems } = presentEvidenceGroup("Unused Components TimeRangeTabs", [
      "TimeRangeTabs",
    ]);
    expect(displayLabel).toBe("Unused components");
    expect(displayItems).toEqual(["TimeRangeTabs"]);
  });

  it("returns original label when nothing remains after stripping", () => {
    const { displayLabel, displayItems } = presentEvidenceGroup("TimeRangeTabs", []);
    expect(displayLabel).toBe("TimeRangeTabs");
    expect(displayItems).toEqual([]);
  });
});
