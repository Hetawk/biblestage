<script setup lang="ts">
defineProps<{ currentSection: string }>();

const emit = defineEmits<{ navigate: [section: string] }>();

const navItems = [
  { label: "Dashboard", icon: "⌂" },
  { label: "Bible", icon: "▤" },
  { label: "Studio", icon: "▣" },
  { label: "Songs", icon: "♫" },
  { label: "Services", icon: "☷" },
  { label: "Media", icon: "▧" },
  { label: "Themes", icon: "◈" },
  { label: "Bible Library", icon: "▥" },
  { label: "History", icon: "↺" },
  { label: "About", icon: "ⓘ" },
];
</script>

<template>
  <aside class="sticky top-0 flex h-screen w-[68px] shrink-0 flex-col self-start overflow-y-auto border-r border-white/10 bg-[#211e1a] px-2 py-4 sm:w-[78px] sm:px-3 md:w-[220px] md:px-4 xl:w-64">
    <a
      class="flex h-11 items-center justify-center gap-2.5 rounded-lg px-1 text-text no-underline md:justify-start md:px-2"
      href="#"
      aria-label="BibleStage home"
      @click.prevent="emit('navigate', 'Bible')"
    >
      <img class="size-9 shrink-0 object-contain" src="/BibleStage-Logo.png" alt="" />
      <span class="hidden font-display text-lg tracking-tight md:inline">
        Bible<span class="text-gold-light">Stage</span>
      </span>
    </a>

    <p class="mb-2 mt-9 hidden px-2 font-mono text-[9px] uppercase tracking-[0.2em] text-muted md:block">
      Workspace
    </p>

    <nav class="mt-7 grid gap-1 md:mt-0" aria-label="Main navigation">
      <button
        v-for="item in navItems"
        :key="item.label"
        class="group flex min-h-10 items-center justify-center gap-3 rounded-lg px-2 text-subtle transition hover:bg-white/5 hover:text-text focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-gold-light md:justify-start md:px-3"
        :class="currentSection === item.label ? 'bg-gold/10 text-gold-light ring-1 ring-inset ring-gold/15' : ''"
        :aria-current="currentSection === item.label ? 'page' : undefined"
        :aria-label="item.label"
        :title="item.label"
        type="button"
        @click="emit('navigate', item.label)"
      >
        <span class="grid size-6 shrink-0 place-items-center text-base" aria-hidden="true">
          {{ item.icon }}
        </span>
        <span class="hidden flex-1 text-left text-[13px] md:inline">{{ item.label }}</span>
        <span
          v-if="item.label === 'Studio'"
          class="hidden font-mono text-[10px] text-muted lg:inline"
        >
          ⌘1
        </span>
      </button>
    </nav>

    <div class="mt-auto grid gap-3">
      <button
        class="flex min-h-10 items-center justify-center gap-3 rounded-lg px-2 text-subtle transition hover:bg-white/5 hover:text-text focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-gold-light md:justify-start md:px-3"
        :class="currentSection === 'Settings' ? 'bg-gold/10 text-gold-light' : ''"
        type="button"
        aria-label="Settings"
        title="Settings"
        @click="emit('navigate', 'Settings')"
      >
        <span class="grid size-6 place-items-center text-base" aria-hidden="true">⚙</span>
        <span class="hidden text-[13px] md:inline">Settings</span>
      </button>

      <div class="flex items-center justify-center gap-2 border-t border-white/10 px-1 pt-3 md:justify-start md:px-2">
        <div class="grid size-8 shrink-0 place-items-center rounded-full border border-gold/30 bg-gold/10 text-xs font-semibold text-gold-light">
          B
        </div>
        <div class="hidden min-w-0 md:block">
          <p class="truncate text-xs font-semibold">BibleStage</p>
          <p class="mt-0.5 text-[10px] text-muted">Local workspace</p>
        </div>
        <span class="ml-auto hidden text-muted md:inline" aria-hidden="true">···</span>
      </div>
    </div>
  </aside>
</template>
