<script setup lang="ts">
import { onBeforeUnmount, onMounted, watch } from "vue";
import PassageLookup from "./components/PassageLookup.vue";
import PassagePanel from "./components/PassagePanel.vue";
import ThemePreview from "./components/ThemePreview.vue";
import { useBibleReader } from "./useBibleReader";
import { useProjection } from "./useProjection";

const emit = defineEmits<{ statusChange: [status: "checking" | "ready" | "offline"] }>();
const reader = useBibleReader();
const projection = useProjection({
  passage: reader.passage,
  secondaryPassage: reader.secondaryPassage,
  reference: reader.reference,
  fontSize: reader.fontSize,
  backgroundId: reader.backgroundId,
});

function handleNavigationKeydown(event: KeyboardEvent): void {
  const previousKeys = ["ArrowLeft", "ArrowUp"];
  const nextKeys = ["ArrowRight", "ArrowDown"];
  if (
    (!previousKeys.includes(event.key) && !nextKeys.includes(event.key))
    || event.repeat
    || event.altKey
    || event.ctrlKey
    || event.metaKey
    || event.shiftKey
  ) return;

  const target = event.target;
  if (
    target instanceof HTMLElement
    && (target.isContentEditable || target.matches("input, textarea, select, [role='textbox']"))
  ) return;

  event.preventDefault();
  void reader.navigatePassage(previousKeys.includes(event.key) ? "previous" : "next");
}

watch(reader.apiStatus, (status) => emit("statusChange", status), { immediate: true });
onMounted(() => document.addEventListener("keydown", handleNavigationKeydown));
onBeforeUnmount(() => {
  document.removeEventListener("keydown", handleNavigationKeydown);
  projection.stopProjection();
});
</script>

<template>
  <div>
    <div class="grid items-start gap-3 xl:grid-cols-[minmax(0,1.05fr)_minmax(400px,0.95fr)] 2xl:grid-cols-[minmax(0,1.1fr)_minmax(480px,0.9fr)]">
      <section class="grid min-w-0 content-start gap-3" aria-label="Bible passage reader">
        <PassageLookup
          v-model:reference="reader.reference.value"
          v-model:translation-id="reader.translationId.value"
          v-model:verse-options="reader.chapterVerses.value"
          v-model:chapter-index-key="reader.chapterIndexKey.value"
          v-model:secondary-language="reader.secondaryLanguage.value"
          v-model:secondary-translation-id="reader.secondaryTranslationId.value"
          :translations="reader.translations.value"
          :secondary-translations="reader.secondaryTranslations.value"
          :books="reader.availableBooks.value"
          :index-loading="reader.indexLoading.value"
          :index-error="reader.indexError.value"
          :loading="reader.loading.value"
          :loading-secondary-translations="reader.loadingSecondaryTranslations.value"
          :error-message="reader.errorMessage.value"
          :secondary-error-message="reader.secondaryErrorMessage.value"
          :translation-label="reader.translationLabel"
          @submit="reader.loadPassage"
        />
        <PassagePanel
          v-model:translation-id="reader.translationId.value"
          v-model:font-size="reader.fontSize.value"
          :passage="reader.passage.value"
          :rendered-passage="reader.renderedPassage.value"
          :translation-label="reader.currentTranslationLabel.value"
          :translation-option-label="reader.translationLabel"
          :translations="reader.translations.value"
          :loading="reader.loading.value"
          :can-navigate-previous-book="reader.canNavigatePreviousBook.value"
          :can-navigate-next-book="reader.canNavigateNextBook.value"
          :can-navigate-previous-chapter="reader.canNavigatePreviousChapter.value"
          :can-navigate-next-chapter="reader.canNavigateNextChapter.value"
          :can-navigate-previous="reader.canNavigatePrevious.value"
          :can-navigate-next="reader.canNavigateNext.value"
          :navigation-in-progress="reader.navigationInProgress.value"
          :projecting="projection.projecting.value"
          :projection-fullscreen="projection.projectionFullscreen.value"
          :supports-projection-fullscreen="projection.supportsProjectionFullscreen"
          :projection-error="projection.errorMessage.value"
          @clear="reader.clearPassage"
          @navigate-previous-book="reader.navigateBook('previous')"
          @navigate-next-book="reader.navigateBook('next')"
          @navigate-previous-chapter="reader.navigateChapter('previous')"
          @navigate-next-chapter="reader.navigateChapter('next')"
          @navigate-previous="reader.navigatePassage('previous')"
          @navigate-next="reader.navigatePassage('next')"
          @project="projection.startProjection"
          @stop-projecting="projection.stopProjection"
          @toggle-projection-fullscreen="projection.toggleProjectionFullscreen"
        />
      </section>

      <aside class="grid min-w-0 content-start gap-3">
        <ThemePreview
          v-model:font-size="reader.fontSize.value"
          v-model:background-id="reader.backgroundId.value"
          :passage="reader.passage.value"
          :rendered-passage="reader.renderedPassage.value"
          :secondary-passage="reader.secondaryPassage.value"
          :rendered-secondary-passage="reader.renderedSecondaryPassage.value"
        />
      </aside>
    </div>

    <footer class="mt-4 flex flex-wrap items-center justify-between gap-2 border-t border-white/10 pt-3 text-[11px] text-muted">
      <span class="font-mono tracking-wider">BUILD 0.1.0</span>
      <span>Passage availability depends on provider access, licensing, and network availability.</span>
    </footer>
  </div>
</template>
