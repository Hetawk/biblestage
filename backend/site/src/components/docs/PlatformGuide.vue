<template>
  <section id="availability" class="scroll-mt-28 border-t border-border pt-10" aria-labelledby="availability-title">
    <p class="text-xs font-bold uppercase tracking-[0.16em] text-gold-dark">05 · Availability</p>
    <h2 id="availability-title" class="mt-3 font-display text-3xl leading-tight sm:text-4xl">
      Current scope and supported platforms
    </h2>

    <div class="mt-6 grid gap-5 md:grid-cols-2">
      <article class="rounded-xl border border-border bg-white/60 p-5">
        <h3 class="font-semibold">Available now</h3>
        <ul class="mt-3 list-disc space-y-2 pl-5 text-base leading-7 text-muted">
          <li>Bible passage lookup, translation selection, and a second-language view.</li>
          <li>Previous/next verse navigation, including chapter and book boundaries.</li>
          <li>Clean separate projection window controlled from the reader workspace.</li>
          <li>Text-size controls and locally bundled backgrounds.</li>
          <li>About and support information.</li>
        </ul>
      </article>
      <article class="rounded-xl border border-border bg-white/60 p-5">
        <h3 class="font-semibold">Still in development</h3>
        <ul class="mt-3 list-disc space-y-2 pl-5 text-base leading-7 text-muted">
          <li>Freeze controls and saved presentation programmes.</li>
          <li>Global hotkeys and wider presentation controls.</li>
          <li>Verified release installers for each supported platform.</li>
          <li>Several sidebar areas, including Studio, Songs, Services, Media, and History.</li>
        </ul>
      </article>
    </div>

    <p class="mt-5 max-w-3xl text-base leading-7 text-muted">
      Windows, macOS, and Linux are target platforms, not yet verified release packages. The screenshots on this page were captured on macOS in a browser preview; they are not native Windows or Linux captures. See
      <RouterLink class="font-semibold text-gold-dark underline underline-offset-4" to="/downloads">Downloads</RouterLink>
      for release availability.
    </p>
    <p class="mt-4 max-w-3xl text-base leading-7 text-muted">
      BibleShow and other presentation tools informed our workflow research. This guide documents BibleStage's own implementation and does not reproduce another product's manual, screenshots, or interface.
    </p>
  </section>
</template>

<script setup lang="ts">
import { RouterLink } from "vue-router";
</script>
