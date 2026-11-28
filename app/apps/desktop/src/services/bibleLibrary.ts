import { invoke, isTauri } from "@tauri-apps/api/core";
import {
  fetchBibleIndex,
  fetchPassage,
  listChapterVerses,
  validateVerseNumbers,
} from "./api/bible";
import type { BiblePackageSummary, Passage, Translation } from "../types/bible";

export function isDesktopApp(): boolean {
  return isTauri();
}

export async function listOfflineTranslations(): Promise<Translation[]> {
  if (!isTauri()) return [];
  return invoke<Translation[]>("list_installed_bibles");
}

export async function listBiblePackages(): Promise<BiblePackageSummary[]> {
  if (!isTauri()) {
    throw new Error("Offline Bible packages are managed in the BibleStage desktop app.");
  }
  return invoke<BiblePackageSummary[]>("list_bible_packages");
}

export async function installBiblePackage(
  packageId: string,
  userConfirmedTerritorialRights: boolean,
): Promise<BiblePackageSummary> {
  if (!isTauri()) {
    throw new Error("Bible packages can only be installed in the BibleStage desktop app.");
  }
  return invoke<BiblePackageSummary>("install_bible_package", {
    packageId,
    userConfirmedTerritorialRights,
  });
}

export async function getChapterVerseNumbers(
  translationId: string,
  bookCode: string,
  chapter: number,
): Promise<number[]> {
  if (translationId.startsWith("local:")) {
    if (!isTauri()) {
      throw new Error("Offline Bible reading is available in the BibleStage desktop app.");
    }
    const verses = await invoke<unknown>("get_bible_chapter_verses", {
      translationId,
      bookCode,
      chapter,
    });
    return validateVerseNumbers(verses);
  }
  return listChapterVerses(bookCode, chapter, translationId);
}

export async function fetchTranslationIndex(translationId: string): Promise<unknown> {
  if (translationId.startsWith("local:")) {
    if (!isTauri()) {
      throw new Error("Offline Bible indexes are available in the BibleStage desktop app.");
    }
    return invoke<unknown>("get_bible_index", { translationId });
  }
  return fetchBibleIndex(translationId);
}

export async function loadPassage(
  reference: string,
  translationId: string,
): Promise<Passage> {
  if (translationId.startsWith("local:")) {
    if (!isTauri()) {
      throw new Error("Offline Bible reading is available in the BibleStage desktop app.");
    }
    return invoke<Passage>("get_bible_passage", { translationId, reference });
  }
  return fetchPassage(reference, translationId);
}
