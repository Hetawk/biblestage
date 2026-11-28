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
