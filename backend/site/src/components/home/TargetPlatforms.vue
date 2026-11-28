<template>
  <section class="border-y border-border bg-white/45 px-5 py-16 sm:px-8">
    <div class="mx-auto grid max-w-7xl gap-8 md:grid-cols-[0.8fr_1.2fr] md:items-center">
      <div>
        <p class="text-xs font-bold uppercase tracking-[0.18em] text-gold-dark">Platform targets</p>
        <h2 class="mt-3 font-display text-3xl leading-tight">Built for desktop teams.</h2>
        <p class="mt-3 text-sm leading-6 text-muted">
          Windows, macOS, and mainstream Linux are the planned targets. Installer downloads are not available yet.
        </p>
      </div>
      <div>
        <ul class="grid gap-3 sm:grid-cols-3">
          <li class="rounded-xl border border-border bg-paper px-4 py-4">
            <p class="font-semibold">Windows</p>
            <p class="mt-1 text-xs leading-5 text-muted">Windows 10/11 · x64 target</p>
          </li>
          <li class="rounded-xl border border-border bg-paper px-4 py-4">
            <p class="font-semibold">macOS</p>
            <p class="mt-1 text-xs leading-5 text-muted">Current and previous two major releases</p>
          </li>
          <li class="rounded-xl border border-border bg-paper px-4 py-4">
            <p class="font-semibold">Linux</p>
            <p class="mt-1 text-xs leading-5 text-muted">Ubuntu LTS, Fedora, and Debian · x64 target</p>
          </li>
        </ul>
        <p class="mt-4 text-xs leading-5 text-muted">
          These are development targets, not a compatibility guarantee. Exact system requirements will be published with verified installers.
        </p>
      </div>
    </div>
  </section>
</template>
