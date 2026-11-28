<script setup lang="ts">
defineProps<{ currentSection: string; collapsed: boolean }>();

const emit = defineEmits<{
  navigate: [section: string];
  toggleSidebar: [];
}>();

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
  <aside
    class="sticky top-0 flex h-screen shrink-0 flex-col self-start overflow-y-auto border-r border-white/10 bg-[#211e1a] py-4 transition-[width,padding] duration-200"
    :class="collapsed ? 'w-[68px] px-2' : 'w-[220px] px-4'"
  >
    <a
      class="flex h-11 items-center justify-center gap-2.5 rounded-lg px-1 text-text no-underline"
      :class="collapsed ? 'justify-center' : 'justify-start px-2'"
      href="#"
      aria-label="BibleStage home"
      @click.prevent="emit('navigate', 'Bible')"
    >
      <img class="size-9 shrink-0 object-contain" src="/BibleStage-Logo.png" alt="" />
      <span v-if="!collapsed" class="font-display text-lg tracking-tight">
        Bible<span class="text-gold-light">Stage</span>
      </span>
    </a>

    <button
      class="mt-3 flex min-h-9 items-center justify-center gap-2 rounded-lg text-subtle transition hover:bg-white/5 hover:text-text focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-gold-light"
      :class="collapsed ? 'w-full' : 'justify-start px-2'"
      :aria-label="collapsed ? 'Expand sidebar' : 'Collapse sidebar'"
      :title="collapsed ? 'Expand sidebar' : 'Collapse sidebar'"
      type="button"
      @click="emit('toggleSidebar')"
    >
      <span aria-hidden="true">{{ collapsed ? "›" : "‹" }}</span>
      <span v-if="!collapsed" class="text-xs">Collapse menu</span>
    </button>

    <p v-if="!collapsed" class="mb-2 mt-5 px-2 font-mono text-[9px] uppercase tracking-[0.2em] text-muted">
      Workspace
    </p>

    <nav class="mt-5 grid gap-1" aria-label="Main navigation">
      <button
        v-for="item in navItems"
        :key="item.label"
        class="group flex min-h-10 items-center gap-3 rounded-lg text-subtle transition hover:bg-white/5 hover:text-text focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-gold-light"
        :class="[
          collapsed ? 'justify-center px-2' : 'justify-start px-3',
          currentSection === item.label ? 'bg-gold/10 text-gold-light ring-1 ring-inset ring-gold/15' : '',
        ]"
        :aria-current="currentSection === item.label ? 'page' : undefined"
        :aria-label="item.label"
        :title="item.label"
        type="button"
        @click="emit('navigate', item.label)"
      >
        <span class="grid size-6 shrink-0 place-items-center text-base" aria-hidden="true">
          {{ item.icon }}
        </span>
        <span v-if="!collapsed" class="flex-1 text-left text-[13px]">{{ item.label }}</span>
      </button>
    </nav>

    <div class="mt-auto grid gap-3">
      <button
        class="flex min-h-10 items-center gap-3 rounded-lg text-subtle transition hover:bg-white/5 hover:text-text focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-gold-light"
        :class="[
          collapsed ? 'justify-center px-2' : 'justify-start px-3',
          currentSection === 'Settings' ? 'bg-gold/10 text-gold-light' : '',
        ]"
        type="button"
        aria-label="Settings"
        title="Settings"
        @click="emit('navigate', 'Settings')"
      >
        <span class="grid size-6 place-items-center text-base" aria-hidden="true">⚙</span>
        <span v-if="!collapsed" class="text-[13px]">Settings</span>
      </button>

      <div
        class="flex items-center gap-2 border-t border-white/10 pt-3"
        :class="collapsed ? 'justify-center px-1' : 'justify-start px-2'"
      >
        <div class="grid size-8 shrink-0 place-items-center rounded-full border border-gold/30 bg-gold/10 text-xs font-semibold text-gold-light">
          B
        </div>
        <div v-if="!collapsed" class="min-w-0">
          <p class="truncate text-xs font-semibold">BibleStage</p>
          <p class="mt-0.5 text-[10px] text-muted">Local workspace</p>
        </div>
        <span v-if="!collapsed" class="ml-auto text-muted" aria-hidden="true">···</span>
      </div>
    </div>
  </aside>
</template>
