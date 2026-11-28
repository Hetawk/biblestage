<script setup lang="ts">
import { computed } from "vue";
import TextScaleControl from "../../../components/TextScaleControl.vue";
import type { Passage } from "../../../types/bible";
import BackgroundPicker from "../../themes/BackgroundPicker.vue";
import { backgroundPresets } from "../../themes/backgroundPresets";

defineProps<{
  passage: Passage | null;
  renderedPassage: string;
  secondaryPassage: Passage | null;
  renderedSecondaryPassage: string;
}>();

const fontSize = defineModel<number>("fontSize", { required: true });
const selectedBackgroundId = defineModel<string>("backgroundId", { required: true });
const activeBackground = computed(
  () => backgroundPresets.find((background) => background.id === selectedBackgroundId.value) ?? backgroundPresets[0],
);
</script>

<template>
  <section class="overflow-hidden rounded-xl border border-white/10 bg-surface shadow-xl shadow-black/10">
    <figure
      class="relative isolate h-[clamp(220px,34vh,360px)] overflow-hidden"
      aria-label="Scripture slide preview"
    >
      <img
        v-if="activeBackground.imageSrc"
        class="absolute inset-0 size-full object-cover"
        :src="activeBackground.imageSrc"
        alt=""
      />
      <div
        v-else
        class="absolute inset-0"
        :style="{ background: activeBackground.cssBackground }"
      />
      <div class="absolute inset-0 bg-black/45" />
      <div class="absolute inset-0 bg-gradient-to-b from-black/25 via-transparent to-black/45" />
      <div class="relative flex h-full flex-col items-center justify-center overflow-y-auto px-5 py-5 text-center sm:px-8 sm:py-6">
        <div v-if="passage?.content" class="w-full space-y-4 rounded-lg bg-black/35 px-4 py-4 shadow-xl backdrop-blur-[2px] sm:px-6 sm:py-5">
          <p
            v-if="passage.reference"
            class="font-mono text-[10px] uppercase tracking-[0.16em] text-white/85"
          >
            {{ passage.reference }}
          </p>
          <div
            class="passage-slide-copy font-display leading-snug text-white"
            :style="{ fontSize: `${fontSize}px` }"
            v-html="renderedPassage"
          />
          <div
            v-if="secondaryPassage?.content"
            class="mx-auto h-px w-20 bg-gold-light/70"
            role="separator"
          />
          <div
            v-if="secondaryPassage?.content"
            class="passage-slide-copy font-display leading-snug text-white"
            :style="{ fontSize: `${fontSize}px` }"
            v-html="renderedSecondaryPassage"
          />
        </div>
      </div>
    </figure>

    <div class="grid gap-3 border-t border-white/10 p-3">
      <BackgroundPicker v-model="selectedBackgroundId" :backgrounds="backgroundPresets" />
      <TextScaleControl id="slide-text-size" v-model="fontSize" label="Slide text size" />
      <p class="text-[11px] leading-4 text-muted">
        Backgrounds are bundled locally for offline use. Photo credits are shown here; a dark overlay improves text contrast.
      </p>
    </div>
  </section>
</template>

<style>
.passage-slide-copy p {
  margin: 0 0 0.65em;
  text-shadow: 0 1px 3px rgb(0 0 0 / 40%);
}

.passage-slide-copy sup {
  color: var(--color-gold-light);
  font: 9px var(--font-mono);
}
</style>
