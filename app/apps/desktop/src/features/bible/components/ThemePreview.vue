<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from "vue";
import TextScaleControl from "../../../components/TextScaleControl.vue";
import type { Passage } from "../../../types/bible";
import BackgroundPicker from "../../themes/BackgroundPicker.vue";
import { backgroundPresets } from "../../themes/backgroundPresets";
import { findMaxFittingFontSize } from "../slideTypography";

const props = defineProps<{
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
const previewViewport = ref<HTMLElement | null>(null);
const previewFrame = ref<HTMLElement | null>(null);
const previewCopy = ref<HTMLElement | null>(null);
const displayFontSize = ref(40);
let resizeObserver: ResizeObserver | undefined;
let fitFrame = 0;

async function fitPreviewText(): Promise<void> {
  await nextTick();
  const frame = previewFrame.value;
  const copy = previewCopy.value;
  if (!frame || !copy || !props.passage?.content) return;

  const requestedSize = Math.min(120, Math.floor(fontSize.value));
  const fittedSize = findMaxFittingFontSize(requestedSize, 12, (size) => {
    copy.style.fontSize = `${size}px`;
    return frame.scrollWidth <= frame.clientWidth && frame.scrollHeight <= frame.clientHeight;
  });
  displayFontSize.value = fittedSize ?? 12;
  copy.style.fontSize = `${displayFontSize.value}px`;
}

function schedulePreviewFit(): void {
  if (fitFrame) window.cancelAnimationFrame(fitFrame);
  fitFrame = window.requestAnimationFrame(() => {
    fitFrame = 0;
    void fitPreviewText();
  });
}

watch(
  () => [props.passage?.content, props.secondaryPassage?.content, fontSize.value],
  schedulePreviewFit,
  { flush: "post" },
);

onMounted(() => {
  if (previewViewport.value) {
    resizeObserver = new ResizeObserver(schedulePreviewFit);
    resizeObserver.observe(previewViewport.value);
  }
  schedulePreviewFit();
});

onBeforeUnmount(() => {
  resizeObserver?.disconnect();
  if (fitFrame) window.cancelAnimationFrame(fitFrame);
});
</script>

<template>
  <section class="overflow-hidden rounded-xl border border-white/10 bg-surface shadow-xl shadow-black/10">
    <figure
      ref="previewViewport"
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
      <div class="relative flex h-full flex-col items-center justify-center overflow-hidden px-5 py-5 text-center sm:px-8 sm:py-6">
        <div
          v-if="passage?.content"
          ref="previewFrame"
          class="max-h-full w-full overflow-auto rounded-lg bg-black/35 px-4 py-4 shadow-xl backdrop-blur-[2px] sm:px-6 sm:py-5"
        >
          <div
            ref="previewCopy"
            class="space-y-4 font-display leading-snug text-white"
            :style="{ fontSize: `${displayFontSize}px` }"
          >
          <p
            v-if="passage.reference"
            class="font-mono text-[10px] uppercase tracking-[0.16em] text-white/85"
          >
            {{ passage.reference }}
          </p>
          <div
            class="passage-slide-copy"
            v-html="renderedPassage"
          />
          <div
            v-if="secondaryPassage?.content"
            class="mx-auto h-px w-20 bg-gold-light/70"
            role="separator"
          />
          <div
            v-if="secondaryPassage?.content"
            class="passage-slide-copy"
            v-html="renderedSecondaryPassage"
          />
          </div>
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
