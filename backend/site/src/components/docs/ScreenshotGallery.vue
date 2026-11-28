<script setup lang="ts">
const screenshots = [
  {
    src: "/docs/screenshots/bible-reader-kjv.png",
    alt: "BibleStage desktop preview showing the KJV passage John 3:16 in the reader and presentation preview.",
    caption: "Bible reader and KJV preview",
  },
  {
    src: "/docs/screenshots/audience-preview-deep-ocean.png",
    alt: "The KJV preview with the Deep ocean background selected.",
    caption: "Background selection",
  },
  {
    src: "/docs/screenshots/about-and-support.png",
    alt: "BibleStage About screen with EKD Digital contact and support information.",
    caption: "About and support",
  },
  {
    src: "/docs/screenshots/bible-reader-compact.png",
    alt: "BibleStage reader with John 3:16 loaded at a compact desktop viewport.",
    caption: "Compact desktop layout",
  },
  {
    src: "/docs/screenshots/background-picker-photos.png",
    alt: "Focused view of the Photos background filter with Golden horizon selected and its local attribution visible.",
    caption: "Photo backgrounds",
    width: 1198,
    height: 680,
  },
];
</script>

<template>
  <section id="screenshots" class="scroll-mt-28 border-t border-border pt-10" aria-labelledby="screenshots-title">
    <p class="text-xs font-bold uppercase tracking-[0.16em] text-gold-dark">04 · Interface</p>
    <h2 id="screenshots-title" class="mt-3 font-display text-3xl leading-tight sm:text-4xl">
      Screenshots
    </h2>
    <p class="mt-4 max-w-3xl text-sm leading-6 text-muted">
      A look at BibleStage's current screens.
    </p>

    <div class="mt-7 grid gap-6">
      <figure
        v-for="screenshot in screenshots"
        :key="screenshot.src"
        class="overflow-hidden rounded-xl border border-border bg-white/60"
      >
        <img
          class="block h-auto w-full"
          :src="screenshot.src"
          :alt="screenshot.alt"
          loading="lazy"
          :width="screenshot.width ?? 1440"
          :height="screenshot.height ?? 900"
        />
        <figcaption class="border-t border-border px-4 py-3 text-xs leading-5 text-muted">
          {{ screenshot.caption }}
        </figcaption>
      </figure>
    </div>
  </section>
</template>
