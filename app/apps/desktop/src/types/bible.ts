export type ApiStatus = "checking" | "ready" | "offline";

export interface Translation {
  id: number | string;
  title?: string;
  local_title?: string;
  abbreviation?: string;
  local_abbreviation?: string;
  language?: string;
  language_tag?: string;
}

export interface Passage {
  reference?: string;
  content?: string;
}

export type TranslationResponse = Translation[] | { data?: Translation[] };
