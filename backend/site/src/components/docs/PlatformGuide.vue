<template>
  <section id="availability" class="scroll-mt-28 border-t border-border pt-10" aria-labelledby="availability-title">
    <p class="text-xs font-bold uppercase tracking-[0.16em] text-gold-dark">05 · App information</p>
    <h2 id="availability-title" class="mt-3 font-display text-3xl leading-tight sm:text-4xl">
      BibleStage for macOS, Windows, and Linux
    </h2>

    <div class="mt-6 grid gap-5 md:grid-cols-2">
      <article class="rounded-xl border border-border bg-white/60 p-5">
        <h3 class="font-semibold">Universal desktop app</h3>
        <ul class="mt-3 list-disc space-y-2 pl-5 text-base leading-7 text-muted">
          <li>Separate macOS installers for Apple Silicon and Intel Macs; choose the one for your processor.</li>
          <li>A native installer for 64-bit Windows computers.</li>
          <li>Linux AppImages for x64 and ARM64; make the downloaded file executable before opening it.</li>
          <li>Passage lookup and edition-specific book, chapter, and verse navigation.</li>
          <li>Live projection window, adjustable text, and locally bundled backgrounds.</li>
          <li>Offline reading for installed Bible packages.</li>
        </ul>
        <RouterLink class="mt-5 inline-flex font-semibold text-gold-dark underline underline-offset-4" to="/downloads">
          Choose a desktop download
        </RouterLink>
      </article>
      <article class="rounded-xl border border-border bg-white/60 p-5">
        <h3 class="font-semibold">Bible translation availability</h3>
        <ul class="mt-3 list-disc space-y-2 pl-5 text-base leading-7 text-muted">
          <li>Online editions depend on provider access and network availability.</li>
          <li>Installed packages remain available for offline reading.</li>
          <li>Packages are offered only when redistribution rights are confirmed.</li>
        </ul>
      </article>
    </div>

    <p class="mt-5 max-w-3xl text-base leading-7 text-muted">
      Bible text availability varies by edition, provider, and licensing terms.
    </p>
    <p class="mt-4 max-w-3xl text-base leading-7 text-muted">
      BibleShow and other presentation tools informed our workflow research. This guide documents BibleStage's own implementation and does not reproduce another product's manual, screenshots, or interface.
    </p>
  </section>
</template>

<script setup lang="ts">
import { RouterLink } from "vue-router";
</script>
