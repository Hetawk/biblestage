import { bibleBooks } from "./bibleBooks";

export interface AvailableBibleBook {
  code: string;
  name: string;
  chapters: number[];
}

export function canonicalBibleIndex(): AvailableBibleBook[] {
  return bibleBooks.map(({ code, name, chapters }) => ({
    code,
    name,
    chapters: Array.from({ length: chapters }, (_, index) => index + 1),
  }));
}

export function parseBibleIndex(value: unknown): AvailableBibleBook[] {
  if (!isRecord(value) || !Array.isArray(value.books) || value.books.length === 0) {
    throw new Error("The Bible provider returned an invalid content index.");
  }

  const bookCodes = new Set<string>();
  const books = value.books.map((item): AvailableBibleBook => {
    if (
      !isRecord(item)
      || typeof item.id !== "string"
      || !/^[A-Z0-9]{3}$/i.test(item.id)
      || typeof item.title !== "string"
      || item.title.trim() === ""
      || !Array.isArray(item.chapters)
      || item.chapters.length === 0
    ) {
      throw new Error("The Bible provider returned an invalid book index.");
    }

    const code = item.id.toUpperCase();
    if (bookCodes.has(code)) {
      throw new Error("The Bible provider returned a duplicate book index.");
    }
    bookCodes.add(code);

    const chapters = item.chapters.map((chapter) => {
      if (!isRecord(chapter)) {
        throw new Error("The Bible provider returned an invalid chapter index.");
      }
      const chapterNumber = parsePositiveNumber(chapter.id);
      if (chapterNumber === null) {
        throw new Error("The Bible provider returned an invalid chapter number.");
      }
      return chapterNumber;
    });

    if (chapters.some((chapter, index) => index > 0 && chapter <= chapters[index - 1])) {
      throw new Error("The Bible provider returned chapters in an invalid order.");
    }

    return { code, name: item.title.trim(), chapters };
  });

  return books;
}

export function parsePositiveNumber(value: unknown): number | null {
  const number = typeof value === "number"
    ? value
    : typeof value === "string" && /^\d+$/.test(value)
      ? Number(value)
      : Number.NaN;
  return Number.isSafeInteger(number) && number > 0 ? number : null;
}

function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === "object" && value !== null;
}
