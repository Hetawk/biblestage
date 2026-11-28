<script setup lang="ts">
const sections = [
  { id: "getting-started", label: "Getting started" },
  { id: "bible-reader", label: "Bible reader" },
  { id: "screenshots", label: "Walkthrough" },
  { id: "keyboard", label: "Keyboard" },
  { id: "availability", label: "Availability" },
];
</script>

<template>
  <nav
    class="rounded-xl border border-border bg-white/60 p-3 sm:p-4"
    aria-label="Documentation sections"
  >
    <div class="flex flex-wrap items-center gap-x-4 gap-y-2">
      <h2 class="text-[11px] font-bold uppercase tracking-[0.16em] text-muted">On this page</h2>
      <ul class="flex flex-wrap gap-1">
        <li v-for="section in sections" :key="section.id">
          <a
            class="block rounded-md px-3 py-2 text-sm text-muted transition hover:bg-paper-deep hover:text-ink focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-gold-dark"
            :href="`#${section.id}`"
          >
            {{ section.label }}
          </a>
        </li>
      </ul>
    </div>
  </nav>
</template>
