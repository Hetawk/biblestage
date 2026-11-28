<script setup lang="ts">
import { computed, onBeforeUnmount, ref, watch } from "vue";
import { bibleBooks } from "../bibleBooks";
import type { AvailableBibleBook } from "../bibleIndex";
import { formatVerseReference, parseVerseReference } from "../passageSelection";
import { translationAbbreviation } from "../translationOptions";
import { getChapterVerseNumbers } from "../../../services/bibleLibrary";
import { validateVerseNumbers } from "../../../services/api/bible";
import type { Translation } from "../../../types/bible";

const reference = defineModel<string>("reference", { required: true });
const translationId = defineModel<string>("translationId", { required: true });
const verseOptions = defineModel<number[]>("verseOptions", { required: true });
const chapterIndexKey = defineModel<string>("chapterIndexKey", { required: true });
const secondaryLanguage = defineModel<string>("secondaryLanguage", { required: true });
const secondaryTranslationId = defineModel<string>("secondaryTranslationId", { required: true });

const props = defineProps<{
  translations: Translation[];
  secondaryTranslations: Translation[];
  books: AvailableBibleBook[];
  indexLoading: boolean;
  indexError: string;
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
  () =>
    props.books.find((book) => book.code === selectedBookCode.value) ?? {
      code: selectedBookCode.value,
      name: bibleBooks.find((book) => book.code === selectedBookCode.value)?.name
        ?? selectedBookCode.value,
      chapters: [],
    },
);
const chapterOptions = computed(() => selectedBook.value.chapters);
const selectedBookAvailable = computed(() =>
  props.books.some((book) => book.code === selectedBookCode.value),
);
const chapterIndexLoading = ref(false);
const chapterIndexError = ref("");
let chapterIndexRequest = 0;
let selectionLoadTimer: number | undefined;
let referenceInputActive = false;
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
const hasNIV = computed(() =>
  props.translations.some((translation) =>
    translationAbbreviation(translation).startsWith("NIV")
    || String(translation.local_title ?? translation.title ?? "").toLowerCase().includes("new international version"),
  ),
);
const hasESV = computed(() =>
  props.translations.some((translation) => {
    const abbreviation = translationAbbreviation(translation);
    const title = String(translation.local_title ?? translation.title ?? "").toLowerCase();
    return abbreviation === "ESV" || title.includes("english standard version");
  }),
);

function scheduleSelectionLoad(): void {
  if (selectionLoadTimer !== undefined) window.clearTimeout(selectionLoadTimer);
  selectionLoadTimer = window.setTimeout(() => {
    selectionLoadTimer = undefined;
    emit("submit");
  }, 250);
}

function openSelectedVerse(): void {
  const verse = Number(selectedVerse.value);
  if (
    chapterIndexKey.value !== currentChapterIndexKey.value
    || !verseOptions.value.includes(verse)
  ) return;

  referenceInputActive = false;
  reference.value = formatVerseReference({
    bookCode: selectedBookCode.value,
    chapter: Number(selectedChapter.value),
    verse,
  });
  if (selectionLoadTimer !== undefined) window.clearTimeout(selectionLoadTimer);
  selectionLoadTimer = undefined;
  emit("submit");
}

function submitManually(): void {
  referenceInputActive = false;
  if (selectionLoadTimer !== undefined) window.clearTimeout(selectionLoadTimer);
  selectionLoadTimer = undefined;
  emit("submit");
}

watch(translationId, () => {
  referenceInputActive = false;
});

watch(
  [() => props.books, () => props.indexLoading],
  ([books, loading]) => {
    if (loading || books.length === 0) return;
    const book = books.find((item) => item.code === selectedBookCode.value);
    if (!book) {
      const firstBook = books[0];
      if (!firstBook) return;
      selectedBookCode.value = firstBook.code;
      selectedChapter.value = String(firstBook.chapters[0]);
      return;
    }
    if (!book.chapters.includes(Number(selectedChapter.value))) {
      selectedChapter.value = String(book.chapters[0]);
    }
  },
  { flush: "sync" },
);

watch(
  reference,
  (value) => {
    const selection = parseVerseReference(value);
    if (!selection) return;
    selectedBookCode.value = selection.bookCode;
    selectedChapter.value = String(selection.chapter);
    selectedVerse.value = String(selection.verse);
  },
  { flush: "sync" },
);

watch(selectedBookCode, () => {
  if (!selectedBookAvailable.value || referenceInputActive) return;
  if (!selectedBook.value.chapters.includes(Number(selectedChapter.value))) {
    selectedChapter.value = String(selectedBook.value.chapters[0]);
  }
});

watch(
  [translationId, selectedBookCode, selectedChapter, () => props.books, () => props.indexLoading],
  async ([translation, bookCode, chapterValue]) => {
    const requestId = ++chapterIndexRequest;
    const indexKey = `${translation}:${bookCode}:${chapterValue}`;
    verseOptions.value = [];
    chapterIndexKey.value = "";
    chapterIndexError.value = "";
    if (props.indexLoading) {
      chapterIndexLoading.value = true;
      return;
    }
    if (!selectedBookAvailable.value) {
      chapterIndexLoading.value = false;
      chapterIndexError.value = "This book is not available in the selected translation.";
      return;
    }
    if (!selectedBook.value.chapters.includes(Number(chapterValue))) {
      chapterIndexLoading.value = false;
      chapterIndexError.value = "This chapter is not available in the selected translation.";
      return;
    }
    chapterIndexLoading.value = true;
    try {
      const verses = validateVerseNumbers(
        await getChapterVerseNumbers(translation, bookCode, Number(chapterValue)),
      );
      if (requestId !== chapterIndexRequest) return;
      verseOptions.value = verses;
      chapterIndexKey.value = indexKey;
      if (!referenceInputActive && !verses.includes(Number(selectedVerse.value))) {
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

watch([selectedBookCode, selectedChapter, selectedVerse, chapterIndexKey], () => {
  if (selectionLoadTimer !== undefined) window.clearTimeout(selectionLoadTimer);
  selectionLoadTimer = undefined;
  const chapter = Number(selectedChapter.value);
  const verse = Number(selectedVerse.value);
  if (
    chapterIndexKey.value !== currentChapterIndexKey.value
    || !selectedBook.value.chapters.includes(chapter)
    || !verseOptions.value.includes(verse)
  ) return;

  reference.value = formatVerseReference({
    bookCode: selectedBookCode.value,
    chapter,
    verse,
  });
  if (!referenceInputActive) scheduleSelectionLoad();
}, { flush: "sync" });

onBeforeUnmount(() => {
  chapterIndexRequest += 1;
  if (selectionLoadTimer !== undefined) window.clearTimeout(selectionLoadTimer);
});
</script>

<template>
  <section class="rounded-xl border border-white/10 bg-surface p-4 shadow-xl shadow-black/5 sm:p-5">
    <div class="flex items-start justify-between">
      <div>
        <p class="font-mono text-[10px] uppercase tracking-[0.18em] text-gold-light">Passage lookup</p>
        <h2 class="mt-1 font-display text-lg font-medium">Open a passage</h2>
      </div>
      <span class="font-mono text-xs text-muted">01</span>
    </div>

    <form class="mt-3" @submit.prevent="submitManually">
      <fieldset class="mb-3 grid grid-cols-[minmax(0,1.4fr)_repeat(2,minmax(0,1fr))] gap-2" aria-label="Browse passage">
        <label class="grid min-w-0 gap-1 text-xs font-semibold text-subtle" for="book">
          Book
          <select
            id="book"
            v-model="selectedBookCode"
            :disabled="indexLoading || books.length === 0"
            class="h-10 min-w-0 rounded-md border border-[#625642] bg-ink px-2 text-sm text-subtle outline-none focus:border-gold-light focus:ring-2 focus:ring-gold-light/15 disabled:opacity-60"
            @change="referenceInputActive = false"
          >
            <option
              v-if="!selectedBookAvailable"
              :value="selectedBookCode"
              disabled
            >
              {{ selectedBook.name }} (not in this translation)
            </option>
            <option v-for="book in books" :key="book.code" :value="book.code">
              {{ book.name }}
            </option>
          </select>
        </label>
        <label class="grid min-w-0 gap-1 text-xs font-semibold text-subtle" for="chapter">
          Chapter
          <select
            id="chapter"
            v-model="selectedChapter"
            :disabled="indexLoading || !selectedBookAvailable"
            class="h-10 min-w-0 rounded-md border border-[#625642] bg-ink px-2 text-sm text-subtle outline-none focus:border-gold-light focus:ring-2 focus:ring-gold-light/15 disabled:opacity-60"
            @change="referenceInputActive = false"
          >
            <option
              v-if="selectedBookAvailable && !chapterOptions.includes(Number(selectedChapter))"
              :value="selectedChapter"
              disabled
            >
              {{ selectedChapter }} (not in this translation)
            </option>
            <option v-for="chapter in chapterOptions" :key="chapter" :value="String(chapter)">
              {{ chapter }}
            </option>
          </select>
        </label>
        <label class="grid min-w-0 gap-1 text-xs font-semibold text-subtle" for="verse">
          Verse
          <select
            id="verse"
            v-model="selectedVerse"
            class="h-10 min-w-0 rounded-md border border-[#625642] bg-ink px-2 text-sm text-subtle outline-none focus:border-gold-light focus:ring-2 focus:ring-gold-light/15"
            :disabled="indexLoading || chapterIndexLoading || verseOptions.length === 0"
            @change="openSelectedVerse"
          >
            <option
              v-if="!verseOptions.includes(Number(selectedVerse))"
              :value="selectedVerse"
              disabled
            >
              {{ selectedVerse }} (not in this chapter)
            </option>
            <option v-for="verse in verseOptions" :key="verse" :value="String(verse)">
              {{ verse }}
            </option>
          </select>
        </label>
      </fieldset>
      <p v-if="indexLoading" class="mb-2 text-xs text-muted" role="status">
        Checking books and chapters for this translation…
      </p>
      <p v-else-if="indexError" class="mb-2 text-xs leading-4 text-danger" role="status">
        {{ indexError }}
      </p>
      <p v-else-if="chapterIndexLoading" class="mb-2 text-xs text-muted" role="status">
        Loading verse numbers for this chapter…
      </p>
      <p v-else-if="chapterIndexError" class="mb-2 text-xs leading-4 text-danger" role="status">
        {{ chapterIndexError }} You can still enter a USFM reference below.
      </p>

      <label class="mb-1.5 block text-xs font-semibold text-subtle" for="reference">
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
            class="h-11 w-full rounded-md border border-[#625642] bg-ink pl-10 pr-3 font-mono text-sm text-text outline-none transition placeholder:text-muted focus:border-gold-light focus:ring-2 focus:ring-gold-light/15"
            autocomplete="off"
            placeholder="JHN.3.16-18"
            @input="referenceInputActive = true"
          />
        </div>
        <button
          class="inline-flex h-11 items-center justify-center gap-3 rounded-md bg-gold px-4 text-sm font-bold text-ink transition hover:bg-gold-light focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-gold-light disabled:cursor-wait disabled:opacity-65"
          type="submit"
          :disabled="loading"
        >
          {{ loading ? "Loading…" : "Open passage" }}
          <span aria-hidden="true">↗</span>
        </button>
      </div>

      <div class="mt-3 grid gap-1.5 sm:grid-cols-[90px_minmax(0,1fr)] sm:items-center">
        <label class="text-xs font-semibold text-subtle" for="translation">Translation</label>
        <select
          id="translation"
          v-model="translationId"
          class="h-10 rounded-md border border-[#625642] bg-ink px-3 text-sm text-subtle outline-none transition focus:border-gold-light focus:ring-2 focus:ring-gold-light/15"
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
      <p v-if="!hasNIV || !hasESV" class="mt-1 text-[11px] leading-4 text-muted">
        <template v-if="!hasNIV">NIV is not listed by the connected provider. </template>
        <template v-else>NIV is available as the 2011 edition. </template>
        <template v-if="!hasESV">ESV is not currently listed; availability depends on your YouVersion API access.</template>
      </p>
      <p class="mt-2 text-xs text-muted">
        Choosing a verse opens it automatically. Typed references still use Open passage or Enter.
      </p>

      <details class="mt-3 border-t border-white/10 pt-2.5">
        <summary class="cursor-pointer text-xs font-semibold text-subtle hover:text-text">
          Add a second language
        </summary>
        <div class="mt-3 grid gap-3 sm:grid-cols-2">
          <label class="grid gap-1 text-xs font-medium text-subtle" for="secondary-language">
            Language
            <select
              id="secondary-language"
              v-model="secondaryLanguage"
              class="h-10 rounded-md border border-[#625642] bg-ink px-3 text-sm text-subtle outline-none focus:border-gold-light focus:ring-2 focus:ring-gold-light/15"
            >
              <option value="">Off</option>
              <option v-for="language in languages" :key="language.code" :value="language.code">
                {{ language.label }}
              </option>
            </select>
          </label>
          <label
            v-if="secondaryLanguage"
            class="grid gap-1 text-xs font-medium text-subtle"
            for="secondary-translation"
          >
            Translation
            <select
              id="secondary-translation"
              v-model="secondaryTranslationId"
              class="h-10 rounded-md border border-[#625642] bg-ink px-3 text-sm text-subtle outline-none focus:border-gold-light focus:ring-2 focus:ring-gold-light/15 disabled:opacity-60"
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
          class="mt-2 text-xs leading-4 text-danger"
          role="status"
        >
          {{ secondaryErrorMessage }}
        </p>
        <p class="mt-2 text-xs leading-4 text-muted">
          The selected reference will load in both translations, stacked on the slide.
        </p>
      </details>

      <div
        v-if="errorMessage"
        class="mt-3 flex gap-2.5 rounded-md border border-danger/30 bg-danger/10 p-3 text-xs leading-5 text-text"
        role="status"
      >
        <span class="grid size-5 shrink-0 place-items-center rounded-full border border-danger text-[10px] font-mono text-danger" aria-hidden="true">
          !
        </span>
        <span>{{ errorMessage }}</span>
      </div>
    </form>
  </section>
</template>
