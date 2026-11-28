<script setup lang="ts">
import { computed, watchEffect } from "vue";
import { useRoute, RouterView } from "vue-router";
import SiteFooter from "./components/SiteFooter.vue";
import SiteHeader from "./components/SiteHeader.vue";

const route = useRoute();
const pageTitle = computed(() => String(route.meta.title ?? "BibleStage"));

watchEffect(() => {
  document.title = pageTitle.value === "Scripture, shared clearly"
    ? "BibleStage — Scripture, shared clearly"
    : `${pageTitle.value} — BibleStage`;
});
</script>

<template>
  <a
    class="sr-only z-50 rounded-md bg-paper px-4 py-3 text-ink focus:not-sr-only focus:fixed focus:left-4 focus:top-4"
    href="#main-content"
  >
    Skip to content
  </a>
  <SiteHeader />
  <main id="main-content" class="min-h-[65vh]">
    <RouterView />
  </main>
  <SiteFooter />
</template>
