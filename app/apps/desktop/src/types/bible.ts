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

export interface BiblePackageSummary {
  id: string;
  name: string;
  abbreviation: string;
  version: string;
  licenseName: string;
  licenseSummary: string;
  sourceUrl: string;
  licenseUrl: string;
  territorialNotice: string | null;
  installed: boolean;
  packageSizeBytes: number | null;
  estimatedDownloadSizeBytes: number;
  checksum: string | null;
  statusMessage: string | null;
  requiresTerritorialConfirmation: boolean;
}

export interface Passage {
  reference?: string;
  content?: string;
}

export type TranslationResponse = Translation[] | { data?: Translation[] };
