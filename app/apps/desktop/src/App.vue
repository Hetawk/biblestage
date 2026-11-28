<script setup lang="ts">
import { computed, ref } from "vue";
import AppHeader from "./components/AppHeader.vue";
import AppSidebar from "./components/AppSidebar.vue";
import AboutView from "./features/about/AboutView.vue";
import BibleWorkspace from "./features/bible/BibleWorkspace.vue";
import type { ApiStatus } from "./types/bible";

const currentSection = ref("Bible");
const apiStatus = ref<ApiStatus>("checking");
const workspaceMessage = computed(
  () => `${currentSection.value} workspace is part of the BibleStage roadmap.`,
);

function selectSection(section: string): void {
  currentSection.value = section;
}
</script>

<template>
  <div class="flex min-h-screen bg-ink text-text">
    <AppSidebar :current-section="currentSection" @navigate="selectSection" />

    <div class="min-w-0 flex-1">
      <AppHeader :current-section="currentSection" :api-status="apiStatus" />

      <main class="mx-auto min-h-[calc(100vh-4rem)] max-w-[1500px] px-4 py-7 sm:px-7 lg:px-10">
        <BibleWorkspace
          v-if="currentSection === 'Bible'"
          @status-change="apiStatus = $event"
        />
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
  </div>
</template>
