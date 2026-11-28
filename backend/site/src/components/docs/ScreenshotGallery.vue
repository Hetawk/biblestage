<script setup lang="ts">
const screenshots = [
  {
    src: "/docs/screenshots/bible-reader-kjv.png",
    alt: "BibleStage desktop preview showing the KJV passage John 3:16 in the reader and presentation preview.",
    caption: "Bible reader and KJV preview · macOS browser preview · 1440 × 900",
  },
  {
    src: "/docs/screenshots/audience-preview-deep-ocean.png",
    alt: "The KJV preview with the Deep ocean background selected.",
    caption: "Background selection · macOS browser preview · 1440 × 900",
  },
  {
    src: "/docs/screenshots/about-and-support.png",
    alt: "BibleStage About screen with EKD Digital contact and support information.",
    caption: "About and support · macOS browser preview · 1440 × 900",
  },
  {
    src: "/docs/screenshots/bible-reader-compact.png",
    alt: "BibleStage reader with John 3:16 loaded at a compact desktop viewport.",
    caption: "Compact desktop layout · macOS browser preview · 1280 × 800",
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
      These images were captured with Playwright from the running development preview. They show real BibleStage screens, not mockups.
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
          width="1440"
          height="900"
        />
        <figcaption class="border-t border-border px-4 py-3 text-xs leading-5 text-muted">
          {{ screenshot.caption }}
        </figcaption>
      </figure>
    </div>
  </section>
</template>
