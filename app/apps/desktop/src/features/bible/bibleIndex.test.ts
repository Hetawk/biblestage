import { describe, expect, it } from "vitest";
import { canonicalBibleIndex, parseBibleIndex } from "./bibleIndex";

describe("Bible content index", () => {
  it("parses the selected translation's actual book and chapter list", () => {
    expect(parseBibleIndex({
      books: [
        {
          id: "PSA",
          title: "Psalms",
          chapters: [{ id: "1" }, { id: 3 }],
        },
      ],
    })).toEqual([{ code: "PSA", name: "Psalms", chapters: [1, 3] }]);
  });

  it("uses the standard canon only for the public-domain KJV edition", () => {
    const index = canonicalBibleIndex();
    expect(index).toHaveLength(66);
    expect(index.find((book) => book.code === "PSA")?.chapters).toHaveLength(150);
  });

  it.each([
    null,
    {},
    { books: [] },
    { books: [{ id: "GEN", title: "Genesis", chapters: [] }] },
    { books: [{ id: "GEN", title: "Genesis", chapters: [{ id: "0" }] }] },
    { books: [{ id: "GEN", title: "Genesis", chapters: [{ id: "2" }, { id: "1" }] }] },
    {
      books: [
        { id: "GEN", title: "Genesis", chapters: [{ id: "1" }] },
        { id: "GEN", title: "Genesis duplicate", chapters: [{ id: "1" }] },
      ],
    },
  ])("rejects malformed or contradictory provider indexes", (index) => {
    expect(() => parseBibleIndex(index)).toThrow();
  });
});
