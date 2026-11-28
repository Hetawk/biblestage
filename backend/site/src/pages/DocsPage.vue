<script setup lang="ts">
import BibleReaderGuide from "../components/docs/BibleReaderGuide.vue";
import DocsNavigation from "../components/docs/DocsNavigation.vue";
import GettingStartedGuide from "../components/docs/GettingStartedGuide.vue";
import KeyboardGuide from "../components/docs/KeyboardGuide.vue";
import PlatformGuide from "../components/docs/PlatformGuide.vue";
import ScreenshotGallery from "../components/docs/ScreenshotGallery.vue";
</script>

<template>
  <div class="bg-paper">
    <header class="mx-auto max-w-7xl px-5 py-16 sm:px-8 sm:py-20">
      <p class="text-xs font-bold uppercase tracking-[0.18em] text-gold-dark">BibleStage help</p>
      <h1 class="mt-4 max-w-3xl font-display text-4xl leading-tight tracking-tight sm:text-6xl">
        Documentation
      </h1>
      <p class="mt-5 max-w-3xl text-base leading-7 text-muted sm:text-lg">
        Instructions for using the current BibleStage desktop preview. This guide marks what works today and what is still planned.
      </p>
      <p class="mt-6 inline-flex rounded-full border border-gold/30 bg-gold/10 px-4 py-2 text-sm font-medium text-gold-dark">
        Development preview · no public desktop installer yet
      </p>
    </header>

    <div class="mx-auto grid max-w-7xl gap-10 px-5 pb-20 sm:px-8 lg:grid-cols-[220px_minmax(0,1fr)]">
      <DocsNavigation />
      <div class="min-w-0 space-y-14">
        <GettingStartedGuide />
        <BibleReaderGuide />
        <KeyboardGuide />
        <ScreenshotGallery />
        <PlatformGuide />
      </div>
    </div>
  </div>
</template>
