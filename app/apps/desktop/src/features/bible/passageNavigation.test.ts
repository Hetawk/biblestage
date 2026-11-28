import { describe, expect, it } from "vitest";
import {
  getAdjacentChapter,
  getAdjacentVerseNumber,
  parseNavigableVerseReference,
} from "./passageNavigation";

describe("Bible passage navigation", () => {
  it("uses the range start when going back and the range end when going forward", () => {
    expect(parseNavigableVerseReference("JHN.3.16-18", "previous")).toEqual({
      bookCode: "JHN",
      chapter: 3,
      verse: 16,
    });
    expect(parseNavigableVerseReference("JHN.3.16-18", "next")).toEqual({
      bookCode: "JHN",
      chapter: 3,
      verse: 18,
    });
  });

  it("rejects unknown books and invalid chapter ranges", () => {
    expect(parseNavigableVerseReference("XYZ.1.1", "next")).toBeNull();
    expect(parseNavigableVerseReference("JHN.22.1", "next")).toBeNull();
    expect(parseNavigableVerseReference("JHN.3.18-16", "next")).toBeNull();
  });

  it("moves through actual verse numbers rather than assuming every number exists", () => {
    expect(getAdjacentVerseNumber([1, 2, 4], 2, "next")).toBe(4);
    expect(getAdjacentVerseNumber([1, 2, 4], 2, "previous")).toBe(1);
    expect(getAdjacentVerseNumber([1, 2, 4], 4, "next")).toBeNull();
  });

  it("moves across chapter and book boundaries without wrapping the Bible", () => {
    expect(getAdjacentChapter({ bookCode: "JHN", chapter: 3 }, "next")).toEqual({
      bookCode: "JHN",
      chapter: 4,
    });
    expect(getAdjacentChapter({ bookCode: "JHN", chapter: 21 }, "next")).toEqual({
      bookCode: "ACT",
      chapter: 1,
    });
    expect(getAdjacentChapter({ bookCode: "ACT", chapter: 1 }, "previous")).toEqual({
      bookCode: "JHN",
      chapter: 21,
    });
    expect(getAdjacentChapter({ bookCode: "GEN", chapter: 1 }, "previous")).toBeNull();
    expect(getAdjacentChapter({ bookCode: "REV", chapter: 22 }, "next")).toBeNull();
  });
});
