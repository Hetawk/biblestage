import { describe, expect, it } from "vitest";
import {
  getAdjacentBook,
  getAdjacentChapter,
  getAdjacentChapterInBook,
  getAdjacentVerseNumber,
  parseNavigableVerseReference,
} from "./passageNavigation";
import { canonicalBibleIndex, type AvailableBibleBook } from "./bibleIndex";

describe("Bible passage navigation", () => {
  const canonicalBooks = canonicalBibleIndex();

  it("uses the range start when going back and the range end when going forward", () => {
    expect(parseNavigableVerseReference("JHN.3.16-18", "previous", canonicalBooks)).toEqual({
      bookCode: "JHN",
      chapter: 3,
      verse: 16,
    });
    expect(parseNavigableVerseReference("JHN.3.16-18", "next", canonicalBooks)).toEqual({
      bookCode: "JHN",
      chapter: 3,
      verse: 18,
    });
  });

  it("rejects unknown books and invalid chapter ranges", () => {
    expect(parseNavigableVerseReference("XYZ.1.1", "next", canonicalBooks)).toBeNull();
    expect(parseNavigableVerseReference("JHN.22.1", "next", canonicalBooks)).toBeNull();
    expect(parseNavigableVerseReference("JHN.3.18-16", "next", canonicalBooks)).toBeNull();
  });

  it("moves through actual verse numbers rather than assuming every number exists", () => {
    expect(getAdjacentVerseNumber([1, 2, 4], 2, "next")).toBe(4);
    expect(getAdjacentVerseNumber([1, 2, 4], 2, "previous")).toBe(1);
    expect(getAdjacentVerseNumber([1, 2, 4], 4, "next")).toBeNull();
  });

  it("moves across chapter and book boundaries without wrapping the Bible", () => {
    expect(getAdjacentChapter({ bookCode: "JHN", chapter: 3 }, "next", canonicalBooks)).toEqual({
      bookCode: "JHN",
      chapter: 4,
    });
    expect(getAdjacentChapter({ bookCode: "JHN", chapter: 21 }, "next", canonicalBooks)).toEqual({
      bookCode: "ACT",
      chapter: 1,
    });
    expect(getAdjacentChapter({ bookCode: "ACT", chapter: 1 }, "previous", canonicalBooks)).toEqual({
      bookCode: "JHN",
      chapter: 21,
    });
    expect(getAdjacentChapter({ bookCode: "GEN", chapter: 1 }, "previous", canonicalBooks)).toBeNull();
    expect(getAdjacentChapter({ bookCode: "REV", chapter: 22 }, "next", canonicalBooks)).toBeNull();
  });

  it("keeps chapter controls within the current book", () => {
    expect(getAdjacentChapterInBook({ bookCode: "JHN", chapter: 3 }, "previous", canonicalBooks)).toEqual({
      bookCode: "JHN",
      chapter: 2,
    });
    expect(getAdjacentChapterInBook({ bookCode: "JHN", chapter: 21 }, "next", canonicalBooks)).toBeNull();
    expect(getAdjacentChapterInBook({ bookCode: "JHN", chapter: 1 }, "previous", canonicalBooks)).toBeNull();
  });

  it("moves book controls to chapter one of the adjacent book without wrapping", () => {
    expect(getAdjacentBook({ bookCode: "JHN", chapter: 3 }, "next", canonicalBooks)).toEqual({
      bookCode: "ACT",
      chapter: 1,
    });
    expect(getAdjacentBook({ bookCode: "JHN", chapter: 3 }, "previous", canonicalBooks)).toEqual({
      bookCode: "LUK",
      chapter: 1,
    });
    expect(getAdjacentBook({ bookCode: "GEN", chapter: 1 }, "previous", canonicalBooks)).toBeNull();
    expect(getAdjacentBook({ bookCode: "REV", chapter: 22 }, "next", canonicalBooks)).toBeNull();
  });

  it("uses the selected edition's chapter and book boundaries", () => {
    const editionBooks: AvailableBibleBook[] = [
      { code: "PSA", name: "Psalms", chapters: [1, 3] },
      { code: "MAT", name: "Matthew", chapters: [2, 4] },
    ];

    expect(parseNavigableVerseReference("PSA.2.1", "next", editionBooks)).toBeNull();
    expect(getAdjacentChapterInBook({ bookCode: "PSA", chapter: 1 }, "next", editionBooks))
      .toEqual({ bookCode: "PSA", chapter: 3 });
    expect(getAdjacentChapter({ bookCode: "PSA", chapter: 3 }, "next", editionBooks))
      .toEqual({ bookCode: "MAT", chapter: 2 });
    expect(getAdjacentBook({ bookCode: "PSA", chapter: 3 }, "next", editionBooks))
      .toEqual({ bookCode: "MAT", chapter: 2 });
  });
});
