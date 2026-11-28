<script setup lang="ts">
import DOMPurify from "dompurify";
import { isTauri } from "@tauri-apps/api/core";
import { emitTo, listen } from "@tauri-apps/api/event";
import { computed, onBeforeUnmount, onMounted, ref } from "vue";
import { backgroundPresets } from "../themes/backgroundPresets";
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
const isNative = isTauri();
let channel: BroadcastChannel | null = null;
let unlistenState: (() => void) | undefined;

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
  } catch (error) {
    connectionError.value = error instanceof Error
      ? error.message
      : "Could not connect to the Bible reader.";
  }
});

onBeforeUnmount(() => {
  unlistenState?.();
  channel?.removeEventListener("message", handleBrowserMessage);
  channel?.close();
});
</script>

<template>
  <main class="relative isolate flex min-h-screen items-center justify-center overflow-hidden bg-ink text-white">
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
      class="absolute inset-x-0 top-5 z-10 px-6 text-center font-mono text-xs font-medium tracking-[0.28em] text-white/75 sm:text-sm"
      aria-label="Projected passage reference"
    >
      {{ state.reference }}
    </p>

    <div v-if="state?.content" class="relative z-10 max-h-screen w-full overflow-y-auto px-6 py-10 text-center sm:px-12 lg:px-20">
      <div class="mx-auto w-full max-w-6xl rounded-xl bg-black/35 px-5 py-6 shadow-2xl backdrop-blur-[2px] sm:px-10 sm:py-9">
        <div
          class="projection-copy font-display leading-snug text-white"
          :style="{ fontSize: `${state.fontSize}px` }"
          v-html="renderedPassage"
        />
        <div v-if="renderedSecondaryPassage" class="mx-auto my-6 h-px w-20 bg-gold-light/70" />
        <div
          v-if="renderedSecondaryPassage"
          class="projection-copy font-display leading-snug text-white"
          :style="{ fontSize: `${state.fontSize}px` }"
          v-html="renderedSecondaryPassage"
        />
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
