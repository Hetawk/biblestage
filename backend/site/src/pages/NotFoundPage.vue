<script setup lang="ts">
import { RouterLink } from "vue-router";
</script>

<template>
  <section class="mx-auto max-w-3xl px-5 py-24 text-center sm:px-8">
    <p class="text-xs font-bold uppercase tracking-[0.18em] text-gold-dark">404 · Page not found</p>
    <h1 class="mt-4 font-display text-4xl leading-tight tracking-tight sm:text-5xl">That page isn't here.</h1>
    <p class="mt-4 text-base leading-7 text-muted">The link may have changed, or the page may not exist yet.</p>
    <RouterLink
      class="mt-8 inline-flex rounded-full bg-ink px-6 py-3 text-sm font-semibold text-white transition hover:bg-green-dark"
      to="/"
    >
      Return to BibleStage
    </RouterLink>
  </section>
</template>
