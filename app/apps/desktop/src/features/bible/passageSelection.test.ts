import { describe, expect, it } from "vitest";
import { bibleBooks } from "./bibleBooks";
import { formatVerseReference, parseVerseReference } from "./passageSelection";

describe("Bible passage selection", () => {
  it("provides all 66 canonical books with chapter counts", () => {
    expect(bibleBooks).toHaveLength(66);
    expect(new Set(bibleBooks.map((book) => book.code)).size).toBe(66);
    expect(bibleBooks.find((book) => book.code === "PSA")?.chapters).toBe(150);
  });

  it("parses and formats single-verse USFM references", () => {
    expect(parseVerseReference("jhn.3.16")).toEqual({
      bookCode: "JHN",
      chapter: 3,
      verse: 16,
    });
    expect(formatVerseReference({ bookCode: "1CO", chapter: 13, verse: 4 })).toBe("1CO.13.4");
  });

  it.each(["JHN.0.1", "JHN.3.0", "JHN.3.16-18", "not a reference"])(
    "does not parse unsupported selector references: %s",
    (reference) => expect(parseVerseReference(reference)).toBeNull(),
  );
});
