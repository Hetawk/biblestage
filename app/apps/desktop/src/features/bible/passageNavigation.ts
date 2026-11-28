import { bibleBooks } from "./bibleBooks";
import type { PassageSelection } from "./passageSelection";

export type NavigationDirection = "previous" | "next";

export interface ChapterSelection {
  bookCode: string;
  chapter: number;
}

const navigableReferencePattern =
  /^([A-Z0-9]{3})\.(\d{1,3})\.(\d{1,3})(?:-(\d{1,3}))?$/i;

export function parseNavigableVerseReference(
  reference: string,
  direction: NavigationDirection,
): PassageSelection | null {
  const match = navigableReferencePattern.exec(reference.trim());
  if (!match) return null;

  const bookCode = match[1].toUpperCase();
  const chapter = Number(match[2]);
  const firstVerse = Number(match[3]);
  const lastVerse = Number(match[4] ?? match[3]);
  const book = bibleBooks.find((item) => item.code === bookCode);
  if (
    !book
    || chapter < 1
    || chapter > book.chapters
    || firstVerse < 1
    || lastVerse < firstVerse
  ) {
    return null;
  }

  return {
    bookCode,
    chapter,
    verse: direction === "next" ? lastVerse : firstVerse,
  };
}

export function getAdjacentVerseNumber(
  verses: number[],
  currentVerse: number,
  direction: NavigationDirection,
): number | null {
  const currentIndex = verses.indexOf(currentVerse);
  if (currentIndex < 0) return null;
  return verses[currentIndex + (direction === "next" ? 1 : -1)] ?? null;
}

export function getAdjacentChapter(
  selection: ChapterSelection,
  direction: NavigationDirection,
): ChapterSelection | null {
  const bookIndex = bibleBooks.findIndex((book) => book.code === selection.bookCode);
  const book = bibleBooks[bookIndex];
  if (!book || selection.chapter < 1 || selection.chapter > book.chapters) return null;

  if (direction === "next") {
    if (selection.chapter < book.chapters) {
      return { bookCode: book.code, chapter: selection.chapter + 1 };
    }
    const nextBook = bibleBooks[bookIndex + 1];
    return nextBook ? { bookCode: nextBook.code, chapter: 1 } : null;
  }

  if (selection.chapter > 1) {
    return { bookCode: book.code, chapter: selection.chapter - 1 };
  }
  const previousBook = bibleBooks[bookIndex - 1];
  return previousBook
    ? { bookCode: previousBook.code, chapter: previousBook.chapters }
    : null;
}
