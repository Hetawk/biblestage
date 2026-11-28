import { describe, expect, it } from "vitest";
import { fitSlideFontSize } from "./slideTypography";

describe("fitSlideFontSize", () => {
  it("uses the largest size for short passages", () => {
    expect(fitSlideFontSize(["In the beginning was the Word."])).toBe(40);
  });

  it("accounts for both languages when fitting a bilingual slide", () => {
    const primary = Array.from({ length: 30 }, () => "word").join(" ");
    const secondary = Array.from({ length: 35 }, () => "mot").join(" ");
    expect(fitSlideFontSize([primary, secondary])).toBe(24);
  });

  it("does not shrink below the readable minimum for long passages", () => {
    const longPassage = Array.from({ length: 220 }, () => "scripture").join(" ");
    expect(fitSlideFontSize([longPassage])).toBe(16);
  });

  it("counts text without including markup", () => {
    expect(fitSlideFontSize(["<p>In the <strong>beginning</strong>.</p>"])).toBe(40);
  });
});
