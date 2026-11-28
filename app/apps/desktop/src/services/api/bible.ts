import { ApiError, getJson } from "./http";
import type { Passage, Translation, TranslationResponse } from "../../types/bible";

export async function listTranslations(language = "en"): Promise<Translation[]> {
  const query = new URLSearchParams({ language });
  const response = await getJson<TranslationResponse>(`/bible/translations?${query}`);
  return Array.isArray(response) ? response : response.data ?? [];
}

export async function fetchPassage(reference: string, translationId: string): Promise<Passage> {
  const query = new URLSearchParams({ translationId });
  return getJson<Passage>(
    `/bible/passages/${encodeURIComponent(reference)}?${query}`,
  );
}

export async function fetchBibleIndex(translationId: string): Promise<unknown> {
  const query = new URLSearchParams({ translationId });
  return getJson<unknown>(`/bible/index?${query}`);
}

export async function listChapterVerses(
  bookCode: string,
  chapter: number,
  translationId: string,
): Promise<number[]> {
  if (!Number.isInteger(chapter) || chapter < 1) {
    throw new Error("Chapter must be a positive number.");
  }

  const query = new URLSearchParams({ translationId });
  try {
    const response = await getJson<{ verses: number[] }>(
      `/bible/chapters/${encodeURIComponent(bookCode)}/${chapter}/verses?${query}`,
    );
    return validateVerseNumbers(response.verses);
  } catch (error) {
    if (
      translationId !== "bibleapi:kjv"
      || !(error instanceof ApiError)
      || error.status !== 404
    ) {
      throw error;
    }
  }

  const response = await fetch(
    `https://bible-api.com/data/kjv/${encodeURIComponent(bookCode)}/${chapter}`,
    { headers: { Accept: "application/json" } },
  );
  if (!response.ok) {
    throw new Error(`Public-domain chapter index request failed (${response.status}).`);
  }

  const payload: unknown = await response.json();
  if (!isRecord(payload) || !Array.isArray(payload.verses)) {
    throw new Error("The public-domain provider returned an invalid chapter index.");
  }
  const verses = payload.verses.map((item) => {
    if (!isRecord(item) || typeof item.verse !== "number") {
      throw new Error("The public-domain provider returned an invalid chapter index.");
    }
    return item.verse;
  });
  return validateVerseNumbers(verses);
}

export function validateVerseNumbers(verses: unknown): number[] {
  if (
    !Array.isArray(verses)
    || verses.length === 0
    || verses.some((verse, index) =>
      !Number.isInteger(verse) || verse < 1 || (index > 0 && verse <= verses[index - 1]),
    )
  ) {
    throw new Error("The Bible provider returned an invalid chapter index.");
  }
  return verses;
}

function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === "object" && value !== null;
}
