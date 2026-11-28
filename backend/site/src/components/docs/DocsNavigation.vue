<script setup lang="ts">
const sections = [
  { id: "getting-started", label: "Getting started" },
  { id: "bible-reader", label: "Bible reader" },
  { id: "keyboard", label: "Keyboard" },
  { id: "screenshots", label: "Screenshots" },
  { id: "availability", label: "Availability" },
];
</script>

<template>
  <nav
    class="h-fit rounded-xl border border-border bg-white/60 p-5 lg:sticky lg:top-28"
    aria-label="Documentation sections"
  >
    <h2 class="text-xs font-bold uppercase tracking-[0.16em] text-muted">On this page</h2>
    <ul class="mt-4 grid gap-1">
      <li v-for="section in sections" :key="section.id">
        <a
          class="block rounded-md px-3 py-2 text-sm text-muted transition hover:bg-paper-deep hover:text-ink"
          :href="`#${section.id}`"
        >
          {{ section.label }}
        </a>
      </li>
    </ul>
  </nav>
</template>
