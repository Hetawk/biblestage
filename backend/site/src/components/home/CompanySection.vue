<template>
  <section class="bg-paper-deep px-5 py-20 sm:px-8 sm:py-24">
    <div class="mx-auto grid max-w-7xl items-center gap-12 lg:grid-cols-[0.8fr_1.2fr]">
      <div class="rounded-2xl border border-border bg-paper p-8 sm:p-10">
        <p class="text-xs font-bold uppercase tracking-[0.18em] text-gold-dark">Built to serve</p>
        <h2 class="mt-4 font-display text-3xl leading-tight">Technology guided by purpose.</h2>
        <p class="mt-4 text-sm leading-6 text-muted">
          BibleStage is built by EKD Digital, a Christian software company working to serve businesses and communities with excellence and KINGDOM principles.
        </p>
        <a
          class="mt-6 inline-flex text-sm font-semibold text-gold-dark underline decoration-gold/40 underline-offset-4 hover:decoration-gold"
          href="https://ekddigital.com/about"
          target="_blank"
          rel="noopener noreferrer"
        >
          More about EKD Digital
        </a>
      </div>
      <div id="about" class="scroll-mt-28">
        <p class="text-xs font-bold uppercase tracking-[0.18em] text-gold-dark">License and availability</p>
        <h2 class="mt-4 max-w-xl font-display text-4xl leading-tight tracking-tight sm:text-5xl">
          Free to use. Not for resale.
        </h2>
        <p class="mt-5 max-w-2xl text-base leading-7 text-muted">
          BibleStage is shared under the Free Use and No-Resale License. The software may be used, modified, and shared without charge; it may not be sold or placed behind paid access.
        </p>
        <p class="mt-4 max-w-2xl text-sm leading-6 text-muted">
          This custom license is source-available, not an OSI-approved open-source license. Bible text and third-party media have separate rights.
        </p>
        <RouterLink class="mt-6 inline-flex text-sm font-semibold text-gold-dark hover:underline" to="/terms">
          Read the terms
          <span class="ml-2" aria-hidden="true">→</span>
        </RouterLink>
      </div>
    </div>
  </section>
</template>

<script setup lang="ts">
import { RouterLink } from "vue-router";
</script>
