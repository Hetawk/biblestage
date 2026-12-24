<script setup lang="ts">
import { watchEffect } from "vue";
import { useRoute, RouterView } from "vue-router";
import SiteFooter from "./components/SiteFooter.vue";
import SiteHeader from "./components/SiteHeader.vue";
import { applyHead } from "./seo/applyHead";
import { notFoundPage, type PageSeo } from "./seo/pages";

const route = useRoute();
watchEffect(() => {
  const page = (route.meta.seo as PageSeo | undefined) ?? null;
  const { title, description } = page ?? notFoundPage;
  applyHead(page, title, description);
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
