<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from "vue";
import TextScaleControl from "../../../components/TextScaleControl.vue";
import type { Passage, Translation } from "../../../types/bible";
import { findMaxFittingFontSize } from "../slideTypography";
import { translationAbbreviation } from "../translationOptions";

const props = defineProps<{
  passage: Passage | null;
  renderedPassage: string;
  translationLabel: string;
  translationOptionLabel: (translation: Translation) => string;
  translations: Translation[];
  loading: boolean;
  canNavigatePrevious: boolean;
  canNavigateNext: boolean;
  canNavigatePreviousChapter: boolean;
  canNavigateNextChapter: boolean;
  canNavigatePreviousBook: boolean;
  canNavigateNextBook: boolean;
  navigationInProgress: boolean;
  projecting: boolean;
  projectionFullscreen: boolean;
  supportsProjectionFullscreen: boolean;
  projectionError: string;
}>();

const emit = defineEmits<{
  clear: [];
  navigatePrevious: [];
  navigateNext: [];
  navigatePreviousChapter: [];
  navigateNextChapter: [];
  navigatePreviousBook: [];
  navigateNextBook: [];
  project: [];
  stopProjecting: [];
  toggleProjectionFullscreen: [];
}>();
const translationId = defineModel<string>("translationId", { required: true });
const fontSize = defineModel<number>("fontSize", { required: true });
const readerFrame = ref<HTMLElement | null>(null);
const readerCopy = ref<HTMLElement | null>(null);
const displayFontSize = ref(22);
let resizeObserver: ResizeObserver | undefined;
let fitFrame = 0;
const hasCurrentTranslation = computed(() =>
  props.translations.some((translation) => String(translation.id) === translationId.value),
);
const selectedTranslationName = computed(() => {
  const translation = props.translations.find(
    (item) => String(item.id) === translationId.value,
  );
  return translation ? props.translationOptionLabel(translation) : props.translationLabel;
});
const selectedTranslationAbbreviation = computed(() => {
  const translation = props.translations.find(
    (item) => String(item.id) === translationId.value,
  );
  return translation
    ? translationAbbreviation(translation) || selectedTranslationName.value
    : selectedTranslationName.value;
});

async function fitReaderText(): Promise<void> {
  await nextTick();
  const frame = readerFrame.value;
  const copy = readerCopy.value;
  if (!frame || !copy || !props.passage?.content) return;

  const requestedSize = Math.floor(fontSize.value);
  const fittedSize = findMaxFittingFontSize(requestedSize, 12, (size) => {
    copy.style.fontSize = `${size}px`;
    return frame.scrollWidth <= frame.clientWidth && frame.scrollHeight <= frame.clientHeight;
  });
  displayFontSize.value = fittedSize ?? 12;
  copy.style.fontSize = `${displayFontSize.value}px`;
}

function scheduleReaderFit(): void {
  if (fitFrame) window.cancelAnimationFrame(fitFrame);
  fitFrame = window.requestAnimationFrame(() => {
    fitFrame = 0;
    void fitReaderText();
  });
}

watch(
  () => [props.renderedPassage, fontSize.value],
  () => {
    if (readerFrame.value) readerFrame.value.scrollTop = 0;
    scheduleReaderFit();
  },
  { flush: "post" },
);

watch(
  readerFrame,
  (frame) => {
    resizeObserver?.disconnect();
    if (frame) resizeObserver?.observe(frame);
  },
  { flush: "post" },
);

onMounted(() => {
  resizeObserver = new ResizeObserver(scheduleReaderFit);
  if (readerFrame.value) resizeObserver.observe(readerFrame.value);
  scheduleReaderFit();
});

onBeforeUnmount(() => {
  resizeObserver?.disconnect();
  if (fitFrame) window.cancelAnimationFrame(fitFrame);
});
</script>

<template>
  <section class="min-w-0 overflow-hidden rounded-xl border border-white/10 bg-surface px-4 pt-3 sm:px-5">
    <div class="grid min-w-0 gap-3 border-b border-white/10 pb-2.5">
      <div class="flex min-w-0 flex-wrap items-center gap-2">
        <span class="truncate font-mono text-xs text-gold-light">
          {{ passage?.reference ?? "Your passage will appear here" }}
        </span>
        <div
          v-if="passage"
          class="relative flex h-9 w-20 shrink-0 items-center rounded border border-gold/25 bg-gold/10 px-2 pr-6 text-sm text-gold-light transition hover:border-gold/60 focus-within:border-gold-light focus-within:ring-2 focus-within:ring-gold-light/20"
          :title="selectedTranslationName"
        >
          <label class="sr-only" for="reader-translation">Passage translation</label>
          <span class="truncate" aria-hidden="true">
            {{ selectedTranslationAbbreviation }}
          </span>
          <select
            id="reader-translation"
            v-model="translationId"
            class="absolute inset-0 size-full cursor-pointer opacity-0 disabled:cursor-wait"
            :disabled="loading || translations.length === 0"
            :title="selectedTranslationName"
          >
            <option v-if="!hasCurrentTranslation" :value="translationId">
              {{ selectedTranslationName }}
            </option>
            <option
              v-for="translation in translations"
              :key="String(translation.id)"
              :value="String(translation.id)"
            >
              {{ translationOptionLabel(translation) }}
            </option>
          </select>
          <span class="pointer-events-none absolute right-2 top-1/2 -translate-y-1/2 text-xs text-gold-light" aria-hidden="true">
            ⌄
          </span>
        </div>
        <button
          v-if="passage"
          class="rounded px-2 py-1 text-xs text-muted transition hover:bg-white/5 hover:text-text focus-visible:outline-2 focus-visible:outline-gold-light"
          type="button"
          @click="emit('clear')"
        >
          Clear
        </button>
      </div>
      <div class="flex min-w-0 flex-wrap items-center gap-2">
        <div class="grid justify-items-center gap-1" role="group" aria-label="Book navigation">
          <span class="font-mono text-[10px] uppercase tracking-wider text-muted">Book</span>
          <div class="flex items-center gap-1">
            <button
              class="grid size-9 place-items-center rounded-md border border-white/15 text-lg text-subtle transition hover:border-gold/50 hover:text-gold-light focus-visible:outline-2 focus-visible:outline-gold-light disabled:cursor-not-allowed disabled:opacity-40"
              type="button"
              aria-label="Previous book"
              title="Go to the first verse of the previous book"
              :disabled="!canNavigatePreviousBook || navigationInProgress"
              @click="emit('navigatePreviousBook')"
            >
              ‹
            </button>
            <button
              class="grid size-9 place-items-center rounded-md border border-white/15 text-lg text-subtle transition hover:border-gold/50 hover:text-gold-light focus-visible:outline-2 focus-visible:outline-gold-light disabled:cursor-not-allowed disabled:opacity-40"
              type="button"
              aria-label="Next book"
              title="Go to the first verse of the next book"
              :disabled="!canNavigateNextBook || navigationInProgress"
              @click="emit('navigateNextBook')"
            >
              ›
            </button>
          </div>
        </div>
        <div class="grid justify-items-center gap-1" role="group" aria-label="Chapter navigation">
          <span class="font-mono text-[10px] uppercase tracking-wider text-muted">Chapter</span>
          <div class="flex items-center gap-1">
            <button
              class="grid size-9 place-items-center rounded-md border border-white/15 text-lg text-subtle transition hover:border-gold/50 hover:text-gold-light focus-visible:outline-2 focus-visible:outline-gold-light disabled:cursor-not-allowed disabled:opacity-40"
              type="button"
              aria-label="Previous chapter"
              title="Go to the first verse of the previous chapter in this book"
              :disabled="!canNavigatePreviousChapter || navigationInProgress"
              @click="emit('navigatePreviousChapter')"
            >
              ‹
            </button>
            <button
              class="grid size-9 place-items-center rounded-md border border-white/15 text-lg text-subtle transition hover:border-gold/50 hover:text-gold-light focus-visible:outline-2 focus-visible:outline-gold-light disabled:cursor-not-allowed disabled:opacity-40"
              type="button"
              aria-label="Next chapter"
              title="Go to the first verse of the next chapter in this book"
              :disabled="!canNavigateNextChapter || navigationInProgress"
              @click="emit('navigateNextChapter')"
            >
              ›
            </button>
          </div>
        </div>
        <div class="grid justify-items-center gap-1" role="group" aria-label="Verse navigation">
          <span class="font-mono text-[10px] uppercase tracking-wider text-muted">Verse</span>
          <div class="flex items-center gap-1">
            <button
              class="grid size-9 place-items-center rounded-md border border-white/15 text-lg text-subtle transition hover:border-gold/50 hover:text-gold-light focus-visible:outline-2 focus-visible:outline-gold-light disabled:cursor-not-allowed disabled:opacity-40"
              type="button"
              aria-label="Previous verse"
              title="Previous verse (Left or Up Arrow)"
              :disabled="!canNavigatePrevious || navigationInProgress"
              @click="emit('navigatePrevious')"
            >
              ‹
            </button>
            <button
              class="grid size-9 place-items-center rounded-md border border-white/15 text-lg text-subtle transition hover:border-gold/50 hover:text-gold-light focus-visible:outline-2 focus-visible:outline-gold-light disabled:cursor-not-allowed disabled:opacity-40"
              type="button"
              aria-label="Next verse"
              title="Next verse (Right or Down Arrow)"
              :disabled="!canNavigateNext || navigationInProgress"
              @click="emit('navigateNext')"
            >
              ›
            </button>
          </div>
        </div>
        <button
          class="h-9 rounded-md bg-gold px-3 text-sm font-bold text-ink transition hover:bg-gold-light focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-gold-light disabled:cursor-not-allowed disabled:opacity-50"
          type="button"
          :disabled="!passage"
          @click="emit('project')"
        >
          {{ projecting ? "Focus projection" : "Project" }}
        </button>
        <button
          v-if="projecting && supportsProjectionFullscreen"
          class="h-9 rounded-md border border-white/15 px-3 text-xs font-semibold text-subtle transition hover:border-gold/50 hover:text-gold-light focus-visible:outline-2 focus-visible:outline-gold-light"
          type="button"
          @click="emit('toggleProjectionFullscreen')"
        >
          {{ projectionFullscreen ? "Exit full screen" : "Full screen" }}
        </button>
        <button
          v-if="projecting"
          class="h-9 rounded-md border border-white/15 px-3 text-xs font-semibold text-subtle transition hover:border-danger/50 hover:text-danger focus-visible:outline-2 focus-visible:outline-danger"
          type="button"
          @click="emit('stopProjecting')"
        >
          Close projection
        </button>
        <TextScaleControl id="reader-text-size" v-model="fontSize" label="Reader text size" />
      </div>
    </div>

    <div
      v-if="passage"
      ref="readerFrame"
      class="max-h-[34vh] overflow-y-auto py-4 font-display leading-relaxed text-text sm:px-2"
    >
      <div
        ref="readerCopy"
        class="passage-copy"
        :style="{ fontSize: `${displayFontSize}px` }"
        v-html="renderedPassage"
      />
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
      <span v-if="displayFontSize < fontSize" role="status">
        Reader text fitted to {{ displayFontSize }} px to keep the passage visible
      </span>
      <span class="font-medium text-gold-light">
        {{ projecting ? "Projection active · updates live" : "Preview only · not sent live" }}
      </span>
    </div>
    <p v-if="projectionError" class="border-t border-danger/20 py-2 text-xs text-danger" role="alert">
      {{ projectionError }}
    </p>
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
