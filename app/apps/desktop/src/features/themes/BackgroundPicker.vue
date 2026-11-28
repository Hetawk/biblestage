<script setup lang="ts">
import { computed, ref } from "vue";
import type { BackgroundCategory, BackgroundPreset } from "./backgrounds/types";

const props = defineProps<{ backgrounds: BackgroundPreset[] }>();

const selectedId = defineModel<string>({ required: true });
const activeFilter = ref<"all" | BackgroundCategory>("all");
const filters: Array<{ id: "all" | BackgroundCategory; label: string }> = [
  { id: "all", label: "All" },
  { id: "artwork", label: "Artwork" },
  { id: "photography", label: "Photos" },
  { id: "gradient", label: "Gradients" },
];
const visibleBackgrounds = computed(() =>
  activeFilter.value === "all"
    ? props.backgrounds
    : props.backgrounds.filter((background) => background.category === activeFilter.value),
);
const selectedBackground = computed(() =>
  props.backgrounds.find((background) => background.id === selectedId.value),
);
</script>

<template>
  <fieldset>
    <legend class="mb-1.5 font-mono text-[11px] uppercase tracking-[0.14em] text-subtle">
      Background
    </legend>
    <div class="mb-1.5 flex flex-wrap gap-1" role="group" aria-label="Filter backgrounds">
      <button
        v-for="filter in filters"
        :key="filter.id"
        class="rounded-md px-2.5 py-1 text-xs font-medium transition focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-gold-light"
        :class="activeFilter === filter.id ? 'bg-gold/15 text-gold-light' : 'text-muted hover:bg-white/5 hover:text-subtle'"
        :aria-pressed="activeFilter === filter.id"
        type="button"
        @click="activeFilter = filter.id"
      >
        {{ filter.label }}
      </button>
    </div>
    <div class="grid max-h-[8.25rem] auto-rows-[3.75rem] grid-cols-3 gap-1.5 overflow-y-auto pr-1">
      <button
        v-for="background in visibleBackgrounds"
        :key="background.id"
        class="overflow-hidden rounded-lg border text-left transition focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-gold-light"
        :class="selectedId === background.id ? 'border-gold ring-1 ring-gold/60' : 'border-white/10 hover:border-white/30'"
        :aria-pressed="selectedId === background.id"
        :aria-label="`Select ${background.label} background`"
        type="button"
        @click="selectedId = background.id"
      >
        <div class="relative h-8 overflow-hidden">
          <img
            v-if="background.imageSrc"
            class="size-full object-cover"
            :src="background.imageSrc"
            alt=""
          />
          <div
            v-else
            class="size-full"
            :style="{ background: background.cssBackground }"
          />
          <div class="absolute inset-0 bg-black/35" />
          <span
            v-if="selectedId === background.id"
            class="absolute right-1 top-1 grid size-4 place-items-center rounded-full bg-gold text-[10px] font-bold text-ink"
            aria-hidden="true"
          >
            ✓
          </span>
        </div>
        <span class="block truncate bg-surface px-1.5 py-0.5 text-[11px] leading-5 text-subtle">
          {{ background.label }}
        </span>
      </button>
    </div>
    <p v-if="selectedBackground?.credit" class="mt-1.5 text-[11px] leading-4 text-muted">
      Photo by {{ selectedBackground.credit.photographer }} · {{ selectedBackground.credit.license }} · stored locally
    </p>
  </fieldset>
</template>
