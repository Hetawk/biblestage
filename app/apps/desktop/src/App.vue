<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from "vue";
import AppHeader from "./components/AppHeader.vue";
import AppSidebar from "./components/AppSidebar.vue";
import AboutView from "./features/about/AboutView.vue";
import BibleLibraryView from "./features/bible-library/BibleLibraryView.vue";
import BibleWorkspace from "./features/bible/BibleWorkspace.vue";
import ProjectionWindow from "./features/bible/ProjectionWindow.vue";
import type { ApiStatus } from "./types/bible";

const isProjectionWindow = new URLSearchParams(window.location.search).get("window") === "projection";
const currentSection = ref("Bible");
const sidebarCollapsed = ref(true);
const focusMode = ref(false);
const focusModeError = ref("");
const apiStatus = ref<ApiStatus>("checking");
const workspaceMessage = computed(
  () => `${currentSection.value} workspace is part of the BibleStage roadmap.`,
);

function selectSection(section: string): void {
  currentSection.value = section;
}

function handleFullscreenChange(): void {
  if (!document.fullscreenElement && focusMode.value) {
    focusMode.value = false;
    focusModeError.value = "";
  }
}

function handleFocusModeKeydown(event: KeyboardEvent): void {
  if (event.key === "Escape" && focusMode.value) {
    void toggleFocusMode();
  }
}

async function toggleFocusMode(): Promise<void> {
  focusModeError.value = "";
  if (focusMode.value) {
    focusMode.value = false;
    if (document.fullscreenElement) {
      try {
        await document.exitFullscreen();
      } catch (error) {
        focusModeError.value = error instanceof Error ? error.message : "Could not exit full-screen mode.";
      }
    }
    return;
  }

  focusMode.value = true;
  if (!document.fullscreenEnabled) {
    focusModeError.value = "Full-screen is unavailable in this browser; focus layout remains active.";
    return;
  }
  try {
    await document.documentElement.requestFullscreen();
  } catch (error) {
    focusModeError.value = error instanceof Error
      ? `Full-screen could not start: ${error.message}`
      : "Full-screen could not start; focus layout remains active.";
  }
}

onMounted(() => {
  document.addEventListener("fullscreenchange", handleFullscreenChange);
  document.addEventListener("keydown", handleFocusModeKeydown);
});
onBeforeUnmount(() => {
  document.removeEventListener("fullscreenchange", handleFullscreenChange);
  document.removeEventListener("keydown", handleFocusModeKeydown);
});
</script>

<template>
  <ProjectionWindow v-if="isProjectionWindow" />
  <div v-else class="flex min-h-screen bg-ink text-text">
    <AppSidebar
      v-if="!focusMode"
      :current-section="currentSection"
      :collapsed="sidebarCollapsed"
      @navigate="selectSection"
      @toggle-sidebar="sidebarCollapsed = !sidebarCollapsed"
    />

    <div class="min-w-0 flex-1">
      <AppHeader
        v-if="!focusMode"
        :current-section="currentSection"
        :api-status="apiStatus"
        @toggle-focus-mode="toggleFocusMode"
      />

      <main
        class="w-full"
        :class="focusMode ? 'min-h-screen px-3 pb-3 pt-16 sm:px-4 lg:px-5' : 'min-h-[calc(100vh-4rem)] px-3 py-3 sm:px-4 lg:px-5'"
      >
        <BibleWorkspace
          v-if="currentSection === 'Bible'"
          @status-change="apiStatus = $event"
        />
        <BibleLibraryView v-else-if="currentSection === 'Bible Library'" />
        <AboutView v-else-if="currentSection === 'About'" />
        <section
          v-else
          class="mx-auto mt-16 max-w-xl rounded-2xl border border-white/10 bg-surface p-8 text-center shadow-2xl shadow-black/10"
        >
          <div class="mx-auto grid size-12 place-items-center rounded-xl border border-gold/30 bg-gold/10 text-xl text-gold-light">
            ✦
          </div>
          <p class="mt-5 font-mono text-[10px] uppercase tracking-[0.2em] text-gold-light">
            BibleStage workspace
          </p>
          <h1 class="mt-3 font-display text-3xl font-medium">{{ currentSection }}</h1>
          <p class="mt-3 text-sm leading-6 text-subtle">{{ workspaceMessage }}</p>
          <button
            class="mt-7 rounded-lg bg-gold px-4 py-2.5 text-sm font-semibold text-ink transition hover:bg-gold-light focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-gold-light"
            type="button"
            @click="selectSection('Bible')"
          >
            Back to Bible reader
          </button>
        </section>
      </main>
    </div>

    <button
      v-if="focusMode"
      class="fixed right-4 top-4 z-50 rounded-lg border border-white/20 bg-ink/90 px-3 py-2 text-xs font-medium text-text shadow-lg backdrop-blur transition hover:border-gold/60 hover:text-gold-light focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-gold-light"
      type="button"
      aria-label="Exit focus mode"
      @click="toggleFocusMode"
    >
      Exit focus
    </button>
    <p
      v-if="focusModeError"
      class="fixed bottom-4 left-4 z-50 max-w-md rounded-lg border border-gold/30 bg-surface px-4 py-3 text-xs text-text shadow-xl"
      role="status"
    >
      {{ focusModeError }}
    </p>
  </div>
</template>
