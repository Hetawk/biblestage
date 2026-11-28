<script setup lang="ts">
import type { BackgroundPreset } from "./backgroundPresets";

defineProps<{ backgrounds: BackgroundPreset[] }>();

const selectedId = defineModel<string>({ required: true });
</script>

<template>
  <fieldset>
    <legend class="mb-2 font-mono text-[9px] uppercase tracking-[0.14em] text-subtle">
      Background
    </legend>
    <div class="grid grid-cols-3 gap-2">
      <button
        v-for="background in backgrounds"
        :key="background.id"
        class="overflow-hidden rounded-lg border text-left transition focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-gold-light"
        :class="selectedId === background.id ? 'border-gold ring-1 ring-gold/60' : 'border-white/10 hover:border-white/30'"
        :aria-pressed="selectedId === background.id"
        :aria-label="`Select ${background.label} background`"
        type="button"
        @click="selectedId = background.id"
      >
        <div class="relative h-10 overflow-hidden sm:h-12">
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
            class="absolute right-1 top-1 grid size-4 place-items-center rounded-full bg-gold text-[9px] font-bold text-ink"
            aria-hidden="true"
          >
            ✓
          </span>
        </div>
        <span class="block truncate bg-surface px-1.5 py-1 text-[9px] text-subtle sm:text-[10px]">
          {{ background.label }}
        </span>
      </button>
    </div>
  </fieldset>
</template>
