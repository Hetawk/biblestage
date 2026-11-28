<script setup lang="ts">
import DOMPurify from "dompurify";
import { isTauri } from "@tauri-apps/api/core";
import { emitTo, listen } from "@tauri-apps/api/event";
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from "vue";
import { backgroundPresets } from "../themes/backgroundPresets";
import { findMaxFittingFontSize } from "./slideTypography";
import {
  isProjectionMessage,
  isProjectionState,
  PROJECTION_CHANNEL,
  PROJECTION_REQUEST_EVENT,
  PROJECTION_STATE_EVENT,
  type ProjectionMessage,
  type ProjectionState,
} from "./projectionProtocol";

const state = ref<ProjectionState | null>(null);
const connectionError = ref("");
const activeBackground = computed(() =>
  backgroundPresets.find((background) => background.id === state.value?.backgroundId)
    ?? backgroundPresets[0],
);
const renderedPassage = computed(() =>
  state.value?.content ? DOMPurify.sanitize(state.value.content) : "",
);
const renderedSecondaryPassage = computed(() =>
  state.value?.secondaryContent ? DOMPurify.sanitize(state.value.secondaryContent) : "",
);
const projectionViewport = ref<HTMLElement | null>(null);
const projectionFrame = ref<HTMLElement | null>(null);
const projectionCopy = ref<HTMLElement | null>(null);
const displayFontSize = ref(40);
const isNative = isTauri();
let channel: BroadcastChannel | null = null;
let unlistenState: (() => void) | undefined;
let resizeObserver: ResizeObserver | undefined;
let fitFrame = 0;

async function fitPassageText(): Promise<void> {
  await nextTick();
  const frame = projectionFrame.value;
  const copy = projectionCopy.value;
  if (!frame || !copy || !state.value?.content) return;

  const requestedSize = Math.min(120, Math.floor(state.value.fontSize));
  const fittedSize = findMaxFittingFontSize(requestedSize, 12, (fontSize) => {
    copy.style.fontSize = `${fontSize}px`;
    return frame.scrollWidth <= frame.clientWidth && frame.scrollHeight <= frame.clientHeight;
  });
  displayFontSize.value = fittedSize ?? 12;
  copy.style.fontSize = `${displayFontSize.value}px`;
}

function schedulePassageFit(): void {
  if (fitFrame) window.cancelAnimationFrame(fitFrame);
  fitFrame = window.requestAnimationFrame(() => {
    fitFrame = 0;
    void fitPassageText();
  });
}

function handleBrowserMessage(event: MessageEvent<unknown>): void {
  if (!isProjectionMessage(event.data)) return;
  const message = event.data;
  if (message.type === "state" && isProjectionState(message.state)) {
    state.value = message.state;
    connectionError.value = "";
  }
}

onMounted(async () => {
  try {
    if (isNative) {
      unlistenState = await listen<unknown>(PROJECTION_STATE_EVENT, (event) => {
        if (isProjectionState(event.payload)) {
          state.value = event.payload;
          connectionError.value = "";
        }
      });
      await emitTo("main", PROJECTION_REQUEST_EVENT);
    } else {
      channel = new BroadcastChannel(PROJECTION_CHANNEL);
      channel.addEventListener("message", handleBrowserMessage);
      channel.postMessage({ type: "request" } satisfies ProjectionMessage);
    }
    if (projectionViewport.value) {
      resizeObserver = new ResizeObserver(schedulePassageFit);
      resizeObserver.observe(projectionViewport.value);
    }
    schedulePassageFit();
  } catch (error) {
    connectionError.value = error instanceof Error
      ? error.message
      : "Could not connect to the Bible reader.";
  }
});

watch(
  () => [state.value?.content, state.value?.secondaryContent, state.value?.fontSize],
  schedulePassageFit,
  { flush: "post" },
);

onBeforeUnmount(() => {
  unlistenState?.();
  channel?.removeEventListener("message", handleBrowserMessage);
  channel?.close();
  resizeObserver?.disconnect();
  if (fitFrame) window.cancelAnimationFrame(fitFrame);
});
</script>

<template>
  <main ref="projectionViewport" class="relative isolate flex h-dvh w-full items-center justify-center overflow-hidden bg-ink text-white">
    <img
      v-if="activeBackground.imageSrc"
      class="absolute inset-0 size-full object-cover"
      :src="activeBackground.imageSrc"
      alt=""
    />
    <div v-else class="absolute inset-0" :style="{ background: activeBackground.cssBackground }" />
    <div class="absolute inset-0 bg-black/45" />
    <div class="absolute inset-0 bg-gradient-to-b from-black/25 via-transparent to-black/45" />

    <p
      v-if="state?.content && state.reference"
      class="absolute inset-x-0 top-3 z-10 px-2 text-center font-mono text-xs font-medium tracking-[0.2em] text-white/75 sm:text-sm"
      aria-label="Projected passage reference"
    >
      {{ state.reference }}
    </p>

    <div
      v-if="state?.content"
      class="relative z-10 flex h-full w-full items-center justify-center px-2 pb-2 pt-12 sm:px-4 sm:pb-4 sm:pt-14"
    >
      <div
        ref="projectionFrame"
        class="mx-auto max-h-full w-full max-w-[96vw] overflow-auto rounded-lg bg-black/35 px-3 py-4 text-center shadow-2xl backdrop-blur-[2px] sm:px-5 sm:py-5"
      >
        <div
          ref="projectionCopy"
          class="projection-copy font-display leading-snug text-white"
          :style="{ fontSize: `${displayFontSize}px` }"
        >
          <div v-html="renderedPassage" />
          <div v-if="renderedSecondaryPassage" class="mx-auto my-6 h-px w-20 bg-gold-light/70" />
          <div v-if="renderedSecondaryPassage" v-html="renderedSecondaryPassage" />
        </div>
      </div>
    </div>
    <div v-else-if="connectionError" class="relative z-10 px-6 text-center">
      <p class="font-display text-xl">{{ connectionError }}</p>
    </div>
    <div v-else class="relative z-10 px-6 text-center">
      <p class="font-display text-2xl">Waiting for a passage</p>
      <p class="mt-2 text-sm text-white/70">Open a passage in the BibleStage reader to begin projecting.</p>
    </div>
  </main>
</template>

<style>
.projection-copy p {
  margin: 0 0 0.65em;
  text-shadow: 0 1px 3px rgb(0 0 0 / 40%);
}

.projection-copy sup {
  color: var(--color-gold-light);
  font: 0.5em var(--font-mono);
}
</style>
