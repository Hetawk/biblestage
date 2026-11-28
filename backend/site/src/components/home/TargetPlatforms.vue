<template>
  <section class="border-y border-border bg-white/45 px-5 py-16 sm:px-8">
    <div class="mx-auto grid max-w-7xl gap-8 md:grid-cols-[0.8fr_1.2fr] md:items-center">
      <div>
        <p class="text-xs font-bold uppercase tracking-[0.18em] text-gold-dark">Desktop apps</p>
        <h2 class="mt-3 font-display text-3xl leading-tight">BibleStage for macOS, Windows, and Linux.</h2>
        <p class="mt-3 text-sm leading-6 text-muted">
          Choose a build for your computer.
        </p>
        <RouterLink class="mt-5 inline-flex font-semibold text-gold-dark underline underline-offset-4" to="/downloads">
          Choose your download
          <span class="ml-2" aria-hidden="true">→</span>
        </RouterLink>
      </div>
      <div class="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
        <article class="rounded-2xl border border-border bg-paper px-6 py-7">
          <p class="text-xs font-bold uppercase tracking-[0.16em] text-gold-dark">macOS</p>
          <p class="mt-3 font-display text-xl">Apple Silicon + Intel</p>
          <p class="mt-2 text-sm leading-6 text-muted">Separate compact installers for each Mac architecture.</p>
        </article>
        <article class="rounded-2xl border border-border bg-paper px-6 py-7">
          <p class="text-xs font-bold uppercase tracking-[0.16em] text-gold-dark">Windows</p>
          <p class="mt-3 font-display text-xl">64-bit Windows</p>
          <p class="mt-2 text-sm leading-6 text-muted">A native installer for Windows computers.</p>
        </article>
        <article class="rounded-2xl border border-border bg-paper px-6 py-7">
          <p class="text-xs font-bold uppercase tracking-[0.16em] text-gold-dark">Linux</p>
          <p class="mt-3 font-display text-xl">x64 + ARM64</p>
          <p class="mt-2 text-sm leading-6 text-muted">AppImage downloads for 64-bit PCs and ARM devices.</p>
        </article>
      </div>
    </div>
  </section>
</template>
