import DOMPurify from "dompurify";
import { computed, onMounted, ref } from "vue";
import { fetchPassage, listTranslations } from "../../services/api/bible";
import type { ApiStatus, Passage, Translation } from "../../types/bible";

export function useBibleReader() {
  const reference = ref("JHN.3.16");
  const translationId = ref("3034");
  const fontSize = ref(22);
  const translations = ref<Translation[]>([]);
  const passage = ref<Passage | null>(null);
  const apiStatus = ref<ApiStatus>("checking");
  const loading = ref(false);
  const errorMessage = ref("");

  const renderedPassage = computed(() =>
    passage.value?.content ? DOMPurify.sanitize(passage.value.content) : "",
  );

  function translationLabel(translation: Translation): string {
    const abbreviation = translation.local_abbreviation ?? translation.abbreviation ?? "";
    const title = translation.local_title ?? translation.title ?? "Bible";
    return abbreviation ? `${abbreviation} · ${title}` : title;
  }

  async function loadTranslations(): Promise<void> {
    try {
      translations.value = await listTranslations();
      apiStatus.value = "ready";
    } catch (error) {
      apiStatus.value = "offline";
      errorMessage.value = errorMessageFrom(error, "Could not load translations");
    }
  }

  async function loadPassage(): Promise<void> {
    const cleanReference = reference.value.trim();
    if (!cleanReference) {
      errorMessage.value = "Enter a USFM reference, for example JHN.3.16-18.";
      return;
    }

    loading.value = true;
    errorMessage.value = "";
    passage.value = null;
    try {
      passage.value = await fetchPassage(cleanReference, translationId.value);
      apiStatus.value = "ready";
    } catch (error) {
      errorMessage.value = errorMessageFrom(error, "Could not load passage");
      if (error instanceof TypeError) apiStatus.value = "offline";
    } finally {
      loading.value = false;
    }
  }

  function clearPassage(): void {
    passage.value = null;
    errorMessage.value = "";
  }

  onMounted(loadTranslations);

  return {
    apiStatus,
    clearPassage,
    errorMessage,
    fontSize,
    loadPassage,
    loading,
    passage,
    reference,
    renderedPassage,
    translationId,
    translationLabel,
    translations,
  };
}

function errorMessageFrom(error: unknown, fallback: string): string {
  return error instanceof Error ? error.message : fallback;
}
