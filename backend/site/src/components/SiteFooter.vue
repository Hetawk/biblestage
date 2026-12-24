<script setup lang="ts">
import { RouterLink } from "vue-router";

const year = new Date().getFullYear();
</script>

<template>
  <footer class="border-t border-border bg-paper-deep">
    <div class="mx-auto grid max-w-7xl gap-10 px-5 py-12 sm:px-8 md:grid-cols-[1.4fr_1fr_1fr]">
      <div>
        <RouterLink class="inline-flex items-center gap-3" to="/">
          <img class="size-10 object-contain" src="/BibleStage-Logo-120.webp" alt="" width="120" height="80" />
          <span class="font-display text-lg font-semibold">BibleStage</span>
        </RouterLink>
        <p class="mt-4 max-w-sm text-sm leading-6 text-muted">
          BibleStage is free-to-use desktop software for preparing and presenting Bible passages. It is developed by EKD Digital.
        </p>
        <a
          class="mt-4 inline-flex text-sm font-semibold text-gold-dark underline decoration-gold/40 underline-offset-4 hover:decoration-gold"
          href="https://ekddigital.com/about"
          target="_blank"
          rel="noopener noreferrer"
        >
          Learn about EKD Digital
        </a>
      </div>

      <div>
        <h2 class="text-xs font-bold uppercase tracking-[0.16em] text-muted">Explore</h2>
        <div class="mt-4 flex flex-col items-start gap-3 text-sm">
          <RouterLink class="hover:text-gold-dark" to="/downloads">Downloads</RouterLink>
          <RouterLink class="hover:text-gold-dark" to="/docs">Documentation</RouterLink>
          <RouterLink class="hover:text-gold-dark" to="/support">Support</RouterLink>
          <RouterLink class="hover:text-gold-dark" to="/terms">Terms of Use</RouterLink>
          <RouterLink class="hover:text-gold-dark" to="/privacy">Privacy</RouterLink>
        </div>
      </div>

      <div>
        <h2 class="text-xs font-bold uppercase tracking-[0.16em] text-muted">Contact</h2>
        <a
          class="mt-4 inline-flex text-sm font-semibold text-gold-dark hover:underline"
          href="mailto:support@ekddigital.com?subject=BibleStage%20support"
        >
          support@ekddigital.com
        </a>
        <p class="mt-3 text-sm leading-6 text-muted">EKD Digital · Building a Better World Through KINGDOM Principles</p>
      </div>
    </div>
    <div class="border-t border-border/80">
      <div class="mx-auto flex max-w-7xl flex-col gap-2 px-5 py-5 text-xs text-muted sm:px-8 md:flex-row md:items-center md:justify-between">
        <p>© {{ year }} EKD Digital. All rights reserved.</p>
        <p>Free to use under the BibleStage Free Use and No-Resale License.</p>
      </div>
    </div>
  </footer>
</template>
