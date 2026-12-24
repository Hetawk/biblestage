<script setup lang="ts">
import { ref } from "vue";
import { RouterLink, useRoute } from "vue-router";

const menuOpen = ref(false);
const route = useRoute();
const navigation = [
  { label: "Features", to: "/#features" },
  { label: "Downloads", to: "/downloads" },
  { label: "Docs", to: "/docs" },
  { label: "About", to: "/#about" },
  { label: "Support", to: "/support" },
];

function closeMenu(): void {
  menuOpen.value = false;
}
</script>

<template>
  <header class="sticky top-0 z-40 border-b border-border/80 bg-paper/95 backdrop-blur">
    <div class="mx-auto flex min-h-18 max-w-7xl items-center justify-between gap-5 px-5 py-3 sm:px-8">
      <RouterLink
        class="flex min-w-0 items-center gap-3 rounded-sm"
        to="/"
        aria-label="BibleStage home"
        @click="closeMenu"
      >
        <img class="size-10 shrink-0 object-contain" src="/BibleStage-Logo-120.webp" alt="" width="120" height="80" />
        <span class="min-w-0">
          <span class="block font-display text-lg font-semibold leading-tight tracking-tight">BibleStage</span>
          <span class="hidden whitespace-nowrap text-[11px] leading-tight text-muted sm:block">Bible presentation software</span>
        </span>
      </RouterLink>

      <button
        class="grid size-10 shrink-0 place-items-center rounded-lg border border-border text-ink lg:hidden"
        type="button"
        :aria-expanded="menuOpen"
        aria-controls="site-navigation"
        :aria-label="menuOpen ? 'Close navigation menu' : 'Open navigation menu'"
        @click="menuOpen = !menuOpen"
      >
        <svg v-if="!menuOpen" aria-hidden="true" class="size-5" viewBox="0 0 24 24" fill="none">
          <path d="M4 7h16M4 12h16M4 17h16" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" />
        </svg>
        <svg v-else aria-hidden="true" class="size-5" viewBox="0 0 24 24" fill="none">
          <path d="m6 6 12 12M18 6 6 18" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" />
        </svg>
      </button>

      <nav
        id="site-navigation"
        class="absolute left-0 right-0 top-full flex flex-col gap-1 border-b border-border bg-paper px-5 py-4 shadow-lg lg:static lg:flex lg:flex-row lg:items-center lg:gap-7 lg:border-0 lg:bg-transparent lg:p-0 lg:shadow-none"
        :class="menuOpen ? 'flex' : 'hidden lg:flex'"
        aria-label="Main navigation"
      >
        <RouterLink
          v-for="item in navigation"
          :key="item.label"
          class="rounded-md px-3 py-2 text-sm font-medium text-muted transition hover:bg-paper-deep hover:text-ink lg:px-0 lg:py-1 lg:hover:bg-transparent"
          :to="item.to"
          :aria-current="route.path === item.to ? 'page' : undefined"
          @click="closeMenu"
        >
          {{ item.label }}
        </RouterLink>
        <RouterLink
          class="mt-2 inline-flex items-center justify-center whitespace-nowrap rounded-full bg-gold-dark px-5 py-2.5 text-sm font-semibold text-white transition hover:bg-ink lg:mt-0"
          to="/downloads"
          @click="closeMenu"
        >
          Get BibleStage
        </RouterLink>
      </nav>
    </div>
  </header>
</template>
