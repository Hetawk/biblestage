import DOMPurify from "dompurify";
import { computed, onMounted, ref, watch } from "vue";
import { listTranslations } from "../../services/api/bible";
import {
  getChapterVerseNumbers,
  listOfflineTranslations,
  loadPassage as loadBiblePassage,
} from "../../services/bibleLibrary";
import type { ApiStatus, Passage, Translation } from "../../types/bible";
import {
  getAdjacentChapter,
  getAdjacentVerseNumber,
  parseNavigableVerseReference,
  type NavigationDirection,
} from "./passageNavigation";
import { formatVerseReference } from "./passageSelection";
import { fitSlideFontSize } from "./slideTypography";
import { mergeTranslations, translationAbbreviation } from "./translationOptions";

export function useBibleReader() {
  const reference = ref("JHN.3.16");
  const translationId = ref("bibleapi:kjv");
  const secondaryLanguage = ref("");
  const secondaryTranslationId = ref("");
  const fontSize = ref(22);
  const backgroundId = ref("mountain-dawn");
  const translations = ref<Translation[]>([]);
  const secondaryTranslations = ref<Translation[]>([]);
  const passage = ref<Passage | null>(null);
  const secondaryPassage = ref<Passage | null>(null);
  const chapterVerses = ref<number[]>([]);
  const apiStatus = ref<ApiStatus>("checking");
  const loading = ref(false);
  const navigationInProgress = ref(false);
  const loadingSecondaryTranslations = ref(false);
  const errorMessage = ref("");
  const secondaryErrorMessage = ref("");
  const loadedReference = ref("");
  const loadedTranslationId = ref("");
  let secondaryLanguageRequest = 0;
  let passageRequest = 0;

  const renderedPassage = computed(() =>
    passage.value?.content ? DOMPurify.sanitize(passage.value.content) : "",
  );
  const renderedSecondaryPassage = computed(() =>
    secondaryPassage.value?.content
      ? DOMPurify.sanitize(secondaryPassage.value.content)
      : "",
  );
  const currentTranslationLabel = computed(() => {
    const translation = translations.value.find(
      (item) => String(item.id) === translationId.value,
    );
    return translation
      ? translationAbbreviation(translation)
      : (translationId.value === "bibleapi:kjv" ? "KJV" : translationId.value);
  });
  const canNavigatePrevious = computed(() => canNavigate("previous"));
  const canNavigateNext = computed(() => canNavigate("next"));

  function canNavigate(direction: NavigationDirection): boolean {
    if (
      !passage.value?.content
      || loading.value
      || navigationInProgress.value
      || loadedReference.value !== reference.value.trim().toUpperCase()
      || loadedTranslationId.value !== translationId.value
    ) {
      return false;
    }

    const selection = parseNavigableVerseReference(reference.value, direction);
    if (!selection || !chapterVerses.value.includes(selection.verse)) return false;
    return getAdjacentVerseNumber(chapterVerses.value, selection.verse, direction) !== null
      || getAdjacentChapter(selection, direction) !== null;
  }

  function translationLabel(translation: Translation): string {
    const abbreviation = translationAbbreviation(translation);
    const title = translation.local_title ?? translation.title ?? "Bible";
    return abbreviation ? `${abbreviation} · ${title}` : title;
  }

  watch([passage, secondaryPassage], ([primary, secondary]) => {
    if (!primary?.content) return;
    fontSize.value = fitSlideFontSize([primary.content, secondary?.content]);
  });

  async function loadTranslations(): Promise<void> {
    let offlineTranslations: Translation[] = [];
    try {
      offlineTranslations = await listOfflineTranslations();
    } catch (error) {
      errorMessage.value = errorMessageFrom(error, "Could not load installed Bible packages.");
    }

    if (
      translationId.value === "bibleapi:kjv"
      && offlineTranslations.some((translation) => translation.id === "local:kjv")
    ) {
      translationId.value = "local:kjv";
    }

    try {
      const onlineTranslations = await listTranslations();
      translations.value = mergeTranslations(onlineTranslations, offlineTranslations);
      apiStatus.value = "ready";
    } catch (error) {
      translations.value = mergeTranslations([], offlineTranslations);
      apiStatus.value = "offline";
      if (offlineTranslations.length === 0) {
        errorMessage.value = errorMessageFrom(error, "Could not load translations");
      } else {
        errorMessage.value = "Online translations are unavailable. Installed Bible packages remain available.";
      }
    }
  }

  watch(secondaryLanguage, async (language) => {
    const requestId = ++secondaryLanguageRequest;
    secondaryTranslations.value = [];
    secondaryTranslationId.value = "";
    secondaryPassage.value = null;
    secondaryErrorMessage.value = "";
    if (!language) return;

    loadingSecondaryTranslations.value = true;
    try {
      const translationsForLanguage = await listTranslations(language);
      if (requestId !== secondaryLanguageRequest) return;
      secondaryTranslations.value = translationsForLanguage;
      if (secondaryTranslations.value.length === 0) {
        secondaryErrorMessage.value = "No translations are available for this language.";
        return;
      }
      secondaryTranslationId.value = String(secondaryTranslations.value[0].id);
    } catch (error) {
      if (requestId !== secondaryLanguageRequest) return;
      secondaryErrorMessage.value = errorMessageFrom(
        error,
        "Could not load translations for this language.",
      );
    } finally {
      if (requestId === secondaryLanguageRequest) {
        loadingSecondaryTranslations.value = false;
      }
    }
  });

  async function loadPassage(): Promise<void> {
    const requestId = ++passageRequest;
    const cleanReference = reference.value.trim();
    if (!cleanReference) {
      loading.value = false;
      errorMessage.value = "Enter a USFM reference, for example JHN.3.16-18.";
      return;
    }

    loading.value = true;
    errorMessage.value = "";
    secondaryErrorMessage.value = "";
    passage.value = null;
    secondaryPassage.value = null;
    loadedReference.value = "";
    loadedTranslationId.value = "";
    try {
      let loadedPassage: Passage;
      try {
        loadedPassage = await loadBiblePassage(cleanReference, translationId.value);
      } catch (error) {
        if (requestId !== passageRequest) return;
        errorMessage.value = errorMessageFrom(error, "Could not load passage");
        if (error instanceof TypeError) apiStatus.value = "offline";
        return;
      }
      if (requestId !== passageRequest) return;

      passage.value = loadedPassage;
      loadedReference.value = cleanReference.toUpperCase();
      loadedTranslationId.value = translationId.value;
      if (!translationId.value.startsWith("local:")) apiStatus.value = "ready";

      if (secondaryTranslationId.value) {
        try {
          const loadedSecondaryPassage = await loadBiblePassage(
            cleanReference,
            secondaryTranslationId.value,
          );
          if (requestId === passageRequest) secondaryPassage.value = loadedSecondaryPassage;
        } catch (error) {
          if (requestId === passageRequest) {
            secondaryErrorMessage.value = errorMessageFrom(
              error,
              "Could not load the second translation.",
            );
          }
        }
      }
    } finally {
      if (requestId === passageRequest) loading.value = false;
    }
  }

  async function navigatePassage(direction: NavigationDirection): Promise<void> {
    if (!canNavigate(direction)) return;

    const selection = parseNavigableVerseReference(reference.value, direction);
    if (!selection) return;

    navigationInProgress.value = true;
    errorMessage.value = "";
    try {
      let nextVerse = getAdjacentVerseNumber(chapterVerses.value, selection.verse, direction);
      let nextBookCode = selection.bookCode;
      let nextChapter = selection.chapter;

      if (nextVerse === null) {
        const adjacentChapter = getAdjacentChapter(selection, direction);
        if (!adjacentChapter) return;
        const verses = await getChapterVerseNumbers(
          translationId.value,
          adjacentChapter.bookCode,
          adjacentChapter.chapter,
        );
        nextVerse = direction === "next" ? verses[0] : verses[verses.length - 1];
        nextBookCode = adjacentChapter.bookCode;
        nextChapter = adjacentChapter.chapter;
      }

      if (!nextVerse) {
        throw new Error("The selected translation has no verse at that position.");
      }
      reference.value = formatVerseReference({
        bookCode: nextBookCode,
        chapter: nextChapter,
        verse: nextVerse,
      });
      await loadPassage();
    } catch (error) {
      errorMessage.value = errorMessageFrom(error, "Could not navigate to the adjacent verse.");
    } finally {
      navigationInProgress.value = false;
    }
  }

  function clearPassage(): void {
    passageRequest += 1;
    loading.value = false;
    passage.value = null;
    secondaryPassage.value = null;
    loadedReference.value = "";
    loadedTranslationId.value = "";
    errorMessage.value = "";
    secondaryErrorMessage.value = "";
  }

  onMounted(loadTranslations);

  return {
    apiStatus,
    backgroundId,
    canNavigateNext,
    canNavigatePrevious,
    chapterVerses,
    clearPassage,
    currentTranslationLabel,
    errorMessage,
    fontSize,
    loadPassage,
    loading,
    navigationInProgress,
    navigatePassage,
    passage,
    reference,
    renderedPassage,
    renderedSecondaryPassage,
    secondaryErrorMessage,
    secondaryLanguage,
    secondaryPassage,
    secondaryTranslationId,
    secondaryTranslations,
    translationId,
    translationLabel,
    translations,
    loadingSecondaryTranslations,
  };
}

function errorMessageFrom(error: unknown, fallback: string): string {
  return error instanceof Error ? error.message : fallback;
}
