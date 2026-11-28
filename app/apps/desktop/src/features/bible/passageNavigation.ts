import type { AvailableBibleBook } from "./bibleIndex";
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
  books: readonly AvailableBibleBook[],
): PassageSelection | null {
  const match = navigableReferencePattern.exec(reference.trim());
  if (!match) return null;

  const bookCode = match[1].toUpperCase();
  const chapter = Number(match[2]);
  const firstVerse = Number(match[3]);
  const lastVerse = Number(match[4] ?? match[3]);
  const book = books.find((item) => item.code === bookCode);
  if (
    !book
    || !book.chapters.includes(chapter)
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
  books: readonly AvailableBibleBook[],
): ChapterSelection | null {
  const bookIndex = books.findIndex((book) => book.code === selection.bookCode);
  const book = books[bookIndex];
  if (!book) return null;
  const chapterIndex = book.chapters.indexOf(selection.chapter);
  if (chapterIndex < 0) return null;

  if (direction === "next") {
    const nextChapter = book.chapters[chapterIndex + 1];
    if (nextChapter !== undefined) {
      return { bookCode: book.code, chapter: nextChapter };
    }
    const nextBook = books[bookIndex + 1];
    const firstChapter = nextBook?.chapters[0];
    return nextBook && firstChapter !== undefined
      ? { bookCode: nextBook.code, chapter: firstChapter }
      : null;
  }

  const previousChapter = book.chapters[chapterIndex - 1];
  if (previousChapter !== undefined) {
    return { bookCode: book.code, chapter: previousChapter };
  }
  const previousBook = books[bookIndex - 1];
  const lastChapter = previousBook?.chapters.at(-1);
  return previousBook && lastChapter !== undefined
    ? { bookCode: previousBook.code, chapter: lastChapter }
    : null;
}

export function getAdjacentChapterInBook(
  selection: ChapterSelection,
  direction: NavigationDirection,
  books: readonly AvailableBibleBook[],
): ChapterSelection | null {
  const book = books.find((item) => item.code === selection.bookCode);
  if (!book) return null;
  const chapterIndex = book.chapters.indexOf(selection.chapter);
  if (chapterIndex < 0) return null;
  const chapter = book.chapters[chapterIndex + (direction === "next" ? 1 : -1)];
  return chapter === undefined ? null : { bookCode: book.code, chapter };
}

export function getAdjacentBook(
  selection: ChapterSelection,
  direction: NavigationDirection,
  books: readonly AvailableBibleBook[],
): ChapterSelection | null {
  const bookIndex = books.findIndex((book) => book.code === selection.bookCode);
  if (bookIndex < 0 || !books[bookIndex].chapters.includes(selection.chapter)) return null;

  const adjacentBook = books[bookIndex + (direction === "next" ? 1 : -1)];
  const firstChapter = adjacentBook?.chapters[0];
  return adjacentBook && firstChapter !== undefined
    ? { bookCode: adjacentBook.code, chapter: firstChapter }
    : null;
}
