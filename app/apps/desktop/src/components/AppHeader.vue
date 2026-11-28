<script setup lang="ts">
import type { ApiStatus } from "../types/bible";

defineProps<{
  currentSection: string;
  apiStatus: ApiStatus;
}>();

const emit = defineEmits<{ toggleFocusMode: [] }>();
</script>

<template>
  <header class="flex h-16 items-center justify-between border-b border-white/10 px-4 sm:px-5 lg:px-7">
    <div class="flex items-center gap-2.5 text-xs text-muted">
      <span>Workspace</span>
      <span aria-hidden="true">/</span>
      <strong class="font-medium text-subtle">{{ currentSection }}</strong>
    </div>

    <div class="flex items-center gap-3 sm:gap-5">
      <span class="flex items-center gap-2 text-[10px] text-subtle sm:text-xs">
        <span
          class="size-1.5 rounded-full"
          :class="{
            'bg-gold': apiStatus === 'checking',
            'bg-green': apiStatus === 'ready',
            'bg-danger': apiStatus === 'offline',
          }"
        />
        <span class="hidden sm:inline">
          {{ apiStatus === "checking" ? "Connecting" : apiStatus === "ready" ? "API connected" : "API offline" }}
        </span>
      </span>
      <button
        class="inline-flex h-8 items-center gap-2 rounded-md border border-white/15 px-2.5 text-[10px] font-medium text-subtle transition hover:border-gold/60 hover:text-gold-light focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-gold-light"
        type="button"
        aria-label="Enter focus mode"
        title="Focus mode"
        @click="emit('toggleFocusMode')"
      >
        <span aria-hidden="true">⛶</span>
        <span class="hidden sm:inline">Focus</span>
      </button>
      <button
        class="grid size-7 place-items-center rounded-full border border-white/15 text-xs text-subtle transition hover:border-gold/60 hover:text-gold-light focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-gold-light"
        type="button"
        aria-label="Help"
      >
        ?
      </button>
      <div class="grid size-8 place-items-center rounded-lg border border-gold/30 bg-gold/10 text-[10px] font-bold text-gold-light" aria-label="BibleStage">
        BS
      </div>
    </div>
  </header>
</template>
