<script setup lang="ts">
import { RouterLink } from "vue-router";
</script>

<template>
  <section class="px-5 py-20 sm:px-8 sm:py-24">
    <div class="mx-auto flex max-w-7xl flex-col items-start justify-between gap-8 rounded-2xl bg-green-dark px-7 py-10 text-white sm:px-12 sm:py-12 md:flex-row md:items-center">
      <div>
        <p class="text-xs font-bold uppercase tracking-[0.18em] text-[#d9c090]">Desktop apps</p>
        <h2 class="mt-3 max-w-2xl font-display text-3xl leading-tight sm:text-4xl">Ready for your next presentation?</h2>
        <p class="mt-4 max-w-2xl text-sm leading-6 text-white/70">
          Get BibleStage for macOS, Windows, and Linux.
        </p>
      </div>
      <RouterLink
        class="inline-flex shrink-0 items-center justify-center rounded-full bg-white px-6 py-3 text-sm font-semibold text-green-dark transition hover:bg-[#f1eadc]"
        to="/downloads"
      >
        Choose your download
        <span class="ml-2" aria-hidden="true">→</span>
      </RouterLink>
    </div>
  </section>
</template>
