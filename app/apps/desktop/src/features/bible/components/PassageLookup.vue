<script setup lang="ts">
import { computed, ref, watch } from "vue";
import { bibleBooks } from "../bibleBooks";
import { formatVerseReference, parseVerseReference } from "../passageSelection";
import { getChapterVerseNumbers } from "../../../services/bibleLibrary";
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
const initialSelection = parseVerseReference(reference.value);
const selectedBookCode = ref(initialSelection?.bookCode ?? "JHN");
const selectedChapter = ref(String(initialSelection?.chapter ?? 3));
const selectedVerse = ref(String(initialSelection?.verse ?? 16));
const selectedBook = computed(
  () => bibleBooks.find((book) => book.code === selectedBookCode.value) ?? bibleBooks[0],
);
const chapterOptions = computed(() =>
  Array.from({ length: selectedBook.value.chapters }, (_, index) => index + 1),
);
const verseOptions = ref<number[]>([]);
const chapterIndexLoading = ref(false);
const chapterIndexError = ref("");
const loadedChapterIndexKey = ref("");
let chapterIndexRequest = 0;
const currentChapterIndexKey = computed(
  () => `${translationId.value}:${selectedBookCode.value}:${selectedChapter.value}`,
);
const languages = [
  { code: "fr", label: "French" },
  { code: "es", label: "Spanish" },
  { code: "pt", label: "Portuguese" },
  { code: "de", label: "German" },
  { code: "sw", label: "Swahili" },
];
const hasKJV = computed(() =>
  props.translations.some((translation) => String(translation.id) === "bibleapi:kjv"),
);

watch(
  reference,
  (value) => {
    const selection = parseVerseReference(value);
    if (!selection || !bibleBooks.some((book) => book.code === selection.bookCode)) return;
    selectedBookCode.value = selection.bookCode;
    selectedChapter.value = String(selection.chapter);
    selectedVerse.value = String(selection.verse);
  },
  { flush: "sync" },
);

watch(selectedBookCode, () => {
  if (Number(selectedChapter.value) > selectedBook.value.chapters) {
    selectedChapter.value = "1";
  }
});

watch(
  [translationId, selectedBookCode, selectedChapter],
  async ([translation, bookCode, chapterValue]) => {
    const requestId = ++chapterIndexRequest;
    const indexKey = `${translation}:${bookCode}:${chapterValue}`;
    verseOptions.value = [];
    loadedChapterIndexKey.value = "";
    chapterIndexError.value = "";
    chapterIndexLoading.value = true;
    try {
      const verses = await getChapterVerseNumbers(translation, bookCode, Number(chapterValue));
      if (requestId !== chapterIndexRequest) return;
      if (
        verses.length === 0
        || verses.some((verse, index) =>
          !Number.isInteger(verse) || verse < 1 || (index > 0 && verse <= verses[index - 1]),
        )
      ) {
        throw new Error("The Bible provider returned an invalid chapter index.");
      }
      verseOptions.value = verses;
      loadedChapterIndexKey.value = indexKey;
      if (!verses.includes(Number(selectedVerse.value))) {
        selectedVerse.value = String(verses[0]);
      }
    } catch (error) {
      if (requestId !== chapterIndexRequest) return;
      chapterIndexError.value = error instanceof Error
        ? error.message
        : "Could not load verse numbers for this chapter.";
    } finally {
      if (requestId === chapterIndexRequest) {
        chapterIndexLoading.value = false;
      }
    }
  },
  { immediate: true },
);

watch([selectedBookCode, selectedChapter, selectedVerse, loadedChapterIndexKey], () => {
  const chapter = Number(selectedChapter.value);
  const verse = Number(selectedVerse.value);
  if (
    loadedChapterIndexKey.value !== currentChapterIndexKey.value
    || chapter > selectedBook.value.chapters
    || !verseOptions.value.includes(verse)
  ) return;

  reference.value = formatVerseReference({
    bookCode: selectedBookCode.value,
    chapter,
    verse,
  });
});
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
      <fieldset class="mb-4 grid grid-cols-[minmax(0,1.4fr)_repeat(2,minmax(0,1fr))] gap-2" aria-label="Browse passage">
        <label class="grid min-w-0 gap-1.5 text-[10px] font-semibold text-subtle" for="book">
          Book
          <select
            id="book"
            v-model="selectedBookCode"
            class="h-9 min-w-0 rounded-md border border-[#625642] bg-ink px-2 text-xs text-subtle outline-none focus:border-gold-light focus:ring-2 focus:ring-gold-light/15"
          >
            <option v-for="book in bibleBooks" :key="book.code" :value="book.code">
              {{ book.name }}
            </option>
          </select>
        </label>
        <label class="grid min-w-0 gap-1.5 text-[10px] font-semibold text-subtle" for="chapter">
          Chapter
          <select
            id="chapter"
            v-model="selectedChapter"
            class="h-9 min-w-0 rounded-md border border-[#625642] bg-ink px-2 text-xs text-subtle outline-none focus:border-gold-light focus:ring-2 focus:ring-gold-light/15"
          >
            <option v-for="chapter in chapterOptions" :key="chapter" :value="String(chapter)">
              {{ chapter }}
            </option>
          </select>
        </label>
        <label class="grid min-w-0 gap-1.5 text-[10px] font-semibold text-subtle" for="verse">
          Verse
          <select
            id="verse"
            v-model="selectedVerse"
            class="h-9 min-w-0 rounded-md border border-[#625642] bg-ink px-2 text-xs text-subtle outline-none focus:border-gold-light focus:ring-2 focus:ring-gold-light/15"
            :disabled="chapterIndexLoading || verseOptions.length === 0"
          >
            <option v-for="verse in verseOptions" :key="verse" :value="String(verse)">
              {{ verse }}
            </option>
          </select>
        </label>
      </fieldset>
      <p v-if="chapterIndexLoading" class="mb-3 text-[10px] text-muted" role="status">
        Loading verse numbers for this chapter…
      </p>
      <p v-else-if="chapterIndexError" class="mb-3 text-[10px] leading-4 text-danger" role="status">
        {{ chapterIndexError }} You can still enter a USFM reference below.
      </p>

      <label class="mb-2 block text-[11px] font-semibold text-subtle" for="reference">
        Or enter a reference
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
          <option v-if="!hasKJV" value="bibleapi:kjv">KJV · King James Version</option>
          <option
            v-for="translation in translations"
            :key="String(translation.id)"
            :value="String(translation.id)"
          >
            {{ translationLabel(translation) }}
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
                {{ translationLabel(translation) }}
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
