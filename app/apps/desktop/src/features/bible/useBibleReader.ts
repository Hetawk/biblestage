import DOMPurify from "dompurify";
import { computed, onMounted, ref, watch } from "vue";
import { fetchPassage, listTranslations } from "../../services/api/bible";
import type { ApiStatus, Passage, Translation } from "../../types/bible";
import { fitSlideFontSize } from "./slideTypography";

export function useBibleReader() {
  const reference = ref("JHN.3.16");
  const translationId = ref("bibleapi:kjv");
  const secondaryLanguage = ref("");
  const secondaryTranslationId = ref("");
  const fontSize = ref(22);
  const translations = ref<Translation[]>([]);
  const secondaryTranslations = ref<Translation[]>([]);
  const passage = ref<Passage | null>(null);
  const secondaryPassage = ref<Passage | null>(null);
  const apiStatus = ref<ApiStatus>("checking");
  const loading = ref(false);
  const loadingSecondaryTranslations = ref(false);
  const errorMessage = ref("");
  const secondaryErrorMessage = ref("");
  let secondaryLanguageRequest = 0;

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
    return translation?.local_abbreviation
      ?? translation?.abbreviation
      ?? (translationId.value === "bibleapi:kjv" ? "KJV" : translationId.value);
  });

  function translationLabel(translation: Translation): string {
    const abbreviation = translation.local_abbreviation ?? translation.abbreviation ?? "";
    const title = translation.local_title ?? translation.title ?? "Bible";
    return abbreviation ? `${abbreviation} · ${title}` : title;
  }

  watch([passage, secondaryPassage], ([primary, secondary]) => {
    if (!primary?.content) return;
    fontSize.value = fitSlideFontSize([primary.content, secondary?.content]);
  });

  async function loadTranslations(): Promise<void> {
    try {
      translations.value = await listTranslations();
      apiStatus.value = "ready";
    } catch (error) {
      apiStatus.value = "offline";
      errorMessage.value = errorMessageFrom(error, "Could not load translations");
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
    const cleanReference = reference.value.trim();
    if (!cleanReference) {
      errorMessage.value = "Enter a USFM reference, for example JHN.3.16-18.";
      return;
    }

    loading.value = true;
    errorMessage.value = "";
    secondaryErrorMessage.value = "";
    passage.value = null;
    secondaryPassage.value = null;
    try {
      try {
        passage.value = await fetchPassage(cleanReference, translationId.value);
        apiStatus.value = "ready";
      } catch (error) {
        errorMessage.value = errorMessageFrom(error, "Could not load passage");
        if (error instanceof TypeError) apiStatus.value = "offline";
        return;
      }

      if (secondaryTranslationId.value) {
        try {
          secondaryPassage.value = await fetchPassage(
            cleanReference,
            secondaryTranslationId.value,
          );
        } catch (error) {
          secondaryErrorMessage.value = errorMessageFrom(
            error,
            "Could not load the second translation.",
          );
        }
      }
    } finally {
      loading.value = false;
    }
  }

  function clearPassage(): void {
    passage.value = null;
    secondaryPassage.value = null;
    errorMessage.value = "";
    secondaryErrorMessage.value = "";
  }

  onMounted(loadTranslations);

  return {
    apiStatus,
    clearPassage,
    currentTranslationLabel,
    errorMessage,
    fontSize,
    loadPassage,
    loading,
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
