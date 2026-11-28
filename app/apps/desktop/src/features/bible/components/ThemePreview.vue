<script setup lang="ts">
import { computed, ref } from "vue";
import TextScaleControl from "../../../components/TextScaleControl.vue";
import type { Passage } from "../../../types/bible";
import BackgroundPicker from "../../themes/BackgroundPicker.vue";
import { backgroundPresets } from "../../themes/backgroundPresets";

defineProps<{
  passage: Passage | null;
  renderedPassage: string;
}>();

const fontSize = defineModel<number>("fontSize", { required: true });
const selectedBackgroundId = ref("mountain-dawn");
const activeBackground = computed(
  () => backgroundPresets.find((background) => background.id === selectedBackgroundId.value) ?? backgroundPresets[0],
);
</script>

<template>
  <section class="overflow-hidden rounded-xl border border-white/10 bg-surface shadow-xl shadow-black/10">
    <figure class="relative isolate overflow-hidden">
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
      <div class="absolute inset-0 bg-gradient-to-t from-black/75 via-black/35 to-black/20" />
      <div class="relative flex min-h-64 flex-col justify-between gap-4 p-4 sm:min-h-72 sm:p-5">
        <div class="flex items-center justify-between gap-2">
          <span class="rounded-full border border-white/20 bg-ink/55 px-2.5 py-1 font-mono text-[9px] uppercase tracking-[0.14em] text-white">
            Audience slide preview
          </span>
          <img class="size-8 object-contain drop-shadow" src="/BibleStage-Logo.png" alt="" />
        </div>
        <div class="mx-auto max-h-48 w-full max-w-[270px] overflow-y-auto rounded-xl border border-white/15 bg-ink/95 px-3 py-3 text-center shadow-2xl backdrop-blur-md">
          <p class="mb-2 font-mono text-[10px] uppercase tracking-[0.16em] text-gold-light">
            {{ passage?.reference ?? "Scripture preview" }}
          </p>
          <div
            v-if="passage?.content"
            class="passage-slide-copy font-display leading-snug text-white"
            :style="{ fontSize: `${fontSize}px` }"
            v-html="renderedPassage"
          />
          <p v-else class="font-display text-base leading-6 text-white">
            Enter a passage to see it on this local background.
          </p>
        </div>
        <figcaption class="text-center font-mono text-[9px] uppercase tracking-[0.15em] text-white/90">
          Offline theme · preview only · not live
        </figcaption>
      </div>
    </figure>

    <div class="grid gap-4 border-t border-white/10 p-4">
      <BackgroundPicker v-model="selectedBackgroundId" :backgrounds="backgroundPresets" />
      <TextScaleControl id="slide-text-size" v-model="fontSize" label="Slide text size" />
      <p class="text-[10px] leading-4 text-muted">
        Original artwork and CSS gradients. A dark text panel keeps white scripture readable across every background.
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
