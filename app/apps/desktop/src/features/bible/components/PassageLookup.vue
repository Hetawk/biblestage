<script setup lang="ts">
import { computed } from "vue";
import type { Translation } from "../../../types/bible";

const reference = defineModel<string>("reference", { required: true });
const translationId = defineModel<string>("translationId", { required: true });
const secondaryLanguage = defineModel<string>("secondaryLanguage", { required: true });
const secondaryTranslationId = defineModel<string>("secondaryTranslationId", { required: true });

const props = defineProps<{
  translations: Translation[];
  secondaryTranslations: Translation[];
  loading: boolean;
  loadingSecondaryTranslations: boolean;
  errorMessage: string;
  secondaryErrorMessage: string;
  translationLabel: (translation: Translation) => string;
}>();

const emit = defineEmits<{ submit: [] }>();
const languages = [
  { code: "fr", label: "French" },
  { code: "es", label: "Spanish" },
  { code: "pt", label: "Portuguese" },
  { code: "de", label: "German" },
  { code: "sw", label: "Swahili" },
];
const hasBSB = computed(() =>
  props.translations.some((translation) => String(translation.id) === "3034"),
);
</script>

<template>
  <section class="rounded-xl border border-white/10 bg-surface p-5 shadow-xl shadow-black/5 sm:p-6">
    <div class="flex items-start justify-between">
      <div>
        <p class="font-mono text-[9px] uppercase tracking-[0.18em] text-gold-light">Passage lookup</p>
        <h2 class="mt-1.5 font-display text-xl font-medium">Open a passage</h2>
      </div>
      <span class="font-mono text-xs text-muted">01</span>
    </div>

    <form class="mt-5" @submit.prevent="emit('submit')">
      <label class="mb-2 block text-[11px] font-semibold text-subtle" for="reference">
        USFM reference
      </label>
      <div class="flex flex-col gap-2 sm:flex-row">
        <div class="relative min-w-0 flex-1">
          <span class="pointer-events-none absolute left-3 top-2.5 text-lg leading-5 text-gold-light" aria-hidden="true">
            ⌕
          </span>
          <input
            id="reference"
            v-model="reference"
            class="h-10 w-full rounded-md border border-[#625642] bg-ink pl-10 pr-3 font-mono text-xs text-text outline-none transition placeholder:text-muted focus:border-gold-light focus:ring-2 focus:ring-gold-light/15"
            autocomplete="off"
            placeholder="JHN.3.16-18"
          />
        </div>
        <button
          class="inline-flex h-10 items-center justify-center gap-3 rounded-md bg-gold px-4 text-xs font-bold text-ink transition hover:bg-gold-light focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-gold-light disabled:cursor-wait disabled:opacity-65"
          type="submit"
          :disabled="loading"
        >
          {{ loading ? "Loading…" : "Open passage" }}
          <span aria-hidden="true">↗</span>
        </button>
      </div>

      <div class="mt-4 grid gap-2 sm:grid-cols-[90px_minmax(0,1fr)] sm:items-center">
        <label class="text-[11px] font-semibold text-subtle" for="translation">Translation</label>
        <select
          id="translation"
          v-model="translationId"
          class="h-10 rounded-md border border-[#625642] bg-ink px-3 text-xs text-subtle outline-none transition focus:border-gold-light focus:ring-2 focus:ring-gold-light/15"
        >
          <option v-if="!hasBSB" value="3034">BSB · Berean Standard Bible (3034)</option>
          <option
            v-for="translation in translations"
            :key="String(translation.id)"
            :value="String(translation.id)"
          >
            {{ translationLabel(translation) }} ({{ translation.id }})
          </option>
        </select>
      </div>
      <p class="mt-3 text-[11px] text-muted">
        Try <code class="font-mono text-[10px] text-gold-light">JHN.3.16</code> or
        <code class="font-mono text-[10px] text-gold-light">1CO.13.4-7</code>.
      </p>

      <details class="mt-4 border-t border-white/10 pt-3">
        <summary class="cursor-pointer text-[11px] font-semibold text-subtle hover:text-text">
          Add a second language
        </summary>
        <div class="mt-3 grid gap-3 sm:grid-cols-2">
          <label class="grid gap-1.5 text-[10px] font-medium text-subtle" for="secondary-language">
            Language
            <select
              id="secondary-language"
              v-model="secondaryLanguage"
              class="h-9 rounded-md border border-[#625642] bg-ink px-3 text-xs text-subtle outline-none focus:border-gold-light focus:ring-2 focus:ring-gold-light/15"
            >
              <option value="">Off</option>
              <option v-for="language in languages" :key="language.code" :value="language.code">
                {{ language.label }}
              </option>
            </select>
          </label>
          <label
            v-if="secondaryLanguage"
            class="grid gap-1.5 text-[10px] font-medium text-subtle"
            for="secondary-translation"
          >
            Translation
            <select
              id="secondary-translation"
              v-model="secondaryTranslationId"
              class="h-9 rounded-md border border-[#625642] bg-ink px-3 text-xs text-subtle outline-none focus:border-gold-light focus:ring-2 focus:ring-gold-light/15 disabled:opacity-60"
              :disabled="loadingSecondaryTranslations || secondaryTranslations.length === 0"
            >
              <option v-if="loadingSecondaryTranslations" value="">Loading translations…</option>
              <option
                v-for="translation in secondaryTranslations"
                :key="String(translation.id)"
                :value="String(translation.id)"
              >
                {{ translationLabel(translation) }} ({{ translation.id }})
              </option>
            </select>
          </label>
        </div>
        <p
          v-if="secondaryErrorMessage"
          class="mt-2 text-[10px] leading-4 text-danger"
          role="status"
        >
          {{ secondaryErrorMessage }}
        </p>
        <p class="mt-2 text-[10px] leading-4 text-muted">
          The selected reference will load in both translations, stacked on the slide.
        </p>
      </details>

      <div
        v-if="errorMessage"
        class="mt-4 flex gap-2.5 rounded-md border border-danger/30 bg-danger/10 p-3 text-[11px] leading-5 text-text"
        role="status"
      >
        <span class="grid size-4 shrink-0 place-items-center rounded-full border border-danger text-[9px] font-mono text-danger" aria-hidden="true">
          !
        </span>
        <span>{{ errorMessage }}</span>
      </div>
    </form>
  </section>
</template>
