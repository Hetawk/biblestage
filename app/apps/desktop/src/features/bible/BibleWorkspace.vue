<script setup lang="ts">
import { watch } from "vue";
import PassageLookup from "./components/PassageLookup.vue";
import PassagePanel from "./components/PassagePanel.vue";
import ThemePreview from "./components/ThemePreview.vue";
import WorkflowPanel from "./components/WorkflowPanel.vue";
import { useBibleReader } from "./useBibleReader";

const emit = defineEmits<{ statusChange: [status: "checking" | "ready" | "offline"] }>();
const reader = useBibleReader();

watch(reader.apiStatus, (status) => emit("statusChange", status), { immediate: true });
</script>

<template>
  <div>
    <section class="mb-7 flex flex-wrap items-end justify-between gap-4">
      <div>
        <p class="font-mono text-[9px] uppercase tracking-[0.2em] text-gold-light">
          Scripture workspace
        </p>
        <h1 class="mt-2 font-display text-3xl font-medium tracking-tight sm:text-4xl">
          Bible reader
        </h1>
        <p class="mt-2 max-w-xl text-sm leading-6 text-subtle">
          Find a passage and prepare it for your next presentation.
        </p>
      </div>
      <div class="flex items-center gap-2 rounded-md border border-gold/25 bg-gold/10 px-2.5 py-2 font-mono text-[9px] uppercase tracking-wider text-gold-light">
        <span
          class="size-1.5 rounded-full"
          :class="reader.apiStatus.value === 'ready' ? 'bg-green' : 'bg-gold'"
        />
        {{ reader.apiStatus.value === "ready" ? "Bible API available" : reader.apiStatus.value === "checking" ? "Checking API" : "Waiting for API" }}
      </div>
    </section>

    <div class="grid items-start gap-4 xl:grid-cols-[minmax(0,1.05fr)_minmax(400px,0.95fr)] 2xl:grid-cols-[minmax(0,1.1fr)_minmax(480px,0.9fr)]">
      <section class="grid min-w-0 gap-4" aria-label="Bible passage reader">
        <PassageLookup
          v-model:reference="reader.reference.value"
          v-model:translation-id="reader.translationId.value"
          v-model:secondary-language="reader.secondaryLanguage.value"
          v-model:secondary-translation-id="reader.secondaryTranslationId.value"
          :translations="reader.translations.value"
          :secondary-translations="reader.secondaryTranslations.value"
          :loading="reader.loading.value"
          :loading-secondary-translations="reader.loadingSecondaryTranslations.value"
          :error-message="reader.errorMessage.value"
          :secondary-error-message="reader.secondaryErrorMessage.value"
          :translation-label="reader.translationLabel"
          @submit="reader.loadPassage"
        />
        <PassagePanel
          v-model:font-size="reader.fontSize.value"
          :passage="reader.passage.value"
          :rendered-passage="reader.renderedPassage.value"
          :translation-label="reader.currentTranslationLabel.value"
          @clear="reader.clearPassage"
        />
      </section>

      <aside class="grid gap-4">
        <ThemePreview
          v-model:font-size="reader.fontSize.value"
          :passage="reader.passage.value"
          :rendered-passage="reader.renderedPassage.value"
          :secondary-passage="reader.secondaryPassage.value"
          :rendered-secondary-passage="reader.renderedSecondaryPassage.value"
        />
        <WorkflowPanel />
      </aside>
    </div>

    <footer class="mt-7 flex flex-wrap items-center justify-between gap-3 border-t border-white/10 pt-4 text-[10px] text-muted">
      <span class="font-mono tracking-wider">BUILD 0.1.0</span>
      <span>Passage availability depends on provider access, licensing, and network availability.</span>
    </footer>
  </div>
</template>
