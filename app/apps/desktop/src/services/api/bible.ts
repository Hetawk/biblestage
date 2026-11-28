import { getJson } from "./http";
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

export async function listChapterVerses(
  bookCode: string,
  chapter: number,
  translationId: string,
): Promise<number[]> {
  const query = new URLSearchParams({ translationId });
  const response = await getJson<{ verses: number[] }>(
    `/bible/chapters/${encodeURIComponent(bookCode)}/${chapter}/verses?${query}`,
  );
  if (!Array.isArray(response.verses) || response.verses.some((verse) => !Number.isInteger(verse) || verse < 1)) {
    throw new Error("The Bible provider returned an invalid chapter index.");
  }
  return response.verses;
}
