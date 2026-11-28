<script setup lang="ts">
import TextScaleControl from "../../../components/TextScaleControl.vue";
import type { Passage } from "../../../types/bible";

defineProps<{
  passage: Passage | null;
  renderedPassage: string;
  translationLabel: string;
}>();

const emit = defineEmits<{ clear: [] }>();
const fontSize = defineModel<number>("fontSize", { required: true });
</script>

<template>
  <section class="min-w-0 overflow-hidden rounded-xl border border-white/10 bg-surface px-4 pt-3 sm:px-5">
    <div class="flex flex-col gap-2 border-b border-white/10 pb-2.5 sm:flex-row sm:items-center sm:justify-between">
      <div class="flex min-w-0 items-center gap-2">
        <span class="truncate font-mono text-xs text-gold-light">
          {{ passage?.reference ?? "Your passage will appear here" }}
        </span>
        <span v-if="passage" class="rounded border border-gold/25 bg-gold/10 px-2 py-1 font-mono text-[11px] text-gold-light">
          {{ translationLabel }}
        </span>
        <button
          v-if="passage"
          class="rounded px-2 py-1 text-xs text-muted transition hover:bg-white/5 hover:text-text focus-visible:outline-2 focus-visible:outline-gold-light"
          type="button"
          @click="emit('clear')"
        >
          Clear
        </button>
      </div>
      <TextScaleControl id="reader-text-size" v-model="fontSize" label="Reader text size" />
    </div>

    <div v-if="passage" class="max-h-[34vh] overflow-y-auto py-4 font-display leading-relaxed text-text sm:px-2">
      <div class="passage-copy" :style="{ fontSize: `${fontSize}px` }" v-html="renderedPassage" />
    </div>
    <div v-else class="flex min-h-36 flex-col items-center justify-center py-4 text-center">
      <div class="grid size-10 place-items-center rounded-xl border border-gold/25 bg-gold/10 text-lg text-gold-light" aria-hidden="true">
        ✦
      </div>
      <p class="mt-3 font-display text-base text-subtle">Scripture reader</p>
      <span class="mt-1 text-xs text-muted">Enter a reference above to read a passage.</span>
    </div>

    <div v-if="passage" class="flex flex-wrap items-center justify-between gap-2 border-t border-white/10 py-2.5 text-[11px] text-muted">
      <span>Fetched through the BibleStage API</span>
      <span class="font-medium text-gold-light">Preview only · not sent live</span>
    </div>
  </section>
</template>

<style>
.passage-copy p {
  margin: 0 0 1em;
}

.passage-copy sup {
  color: var(--color-gold-light);
  font: 10px var(--font-mono);
}
</style>
