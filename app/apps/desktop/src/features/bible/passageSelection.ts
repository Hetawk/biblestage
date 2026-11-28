export interface PassageSelection {
  bookCode: string;
  chapter: number;
  verse: number;
}

const verseReferencePattern = /^([A-Z0-9]{3})\.(\d{1,3})\.(\d{1,3})$/i;

export function parseVerseReference(reference: string): PassageSelection | null {
  const match = verseReferencePattern.exec(reference.trim());
  if (!match) return null;

  const chapter = Number(match[2]);
  const verse = Number(match[3]);
  if (chapter < 1 || verse < 1) return null;

  return {
    bookCode: match[1].toUpperCase(),
    chapter,
    verse,
  };
}

export function formatVerseReference(selection: PassageSelection): string {
  return `${selection.bookCode}.${selection.chapter}.${selection.verse}`;
}
