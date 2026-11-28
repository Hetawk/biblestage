<template>
  <section class="hero-art relative isolate overflow-hidden text-white">
    <div class="relative mx-auto grid max-w-7xl items-center gap-14 px-5 py-20 sm:px-8 sm:py-28 lg:grid-cols-[1fr_0.9fr] lg:gap-20 lg:py-32">
      <div>
        <p class="inline-flex items-center gap-2 rounded-full border border-white/15 bg-white/5 px-3 py-1.5 text-xs font-medium text-white/85">
          <span class="size-1.5 rounded-full bg-[#d2a35a]"></span>
          In development · Free to use
        </p>
        <h1 class="mt-7 max-w-2xl font-display text-5xl leading-[1.04] font-medium tracking-tight sm:text-6xl lg:text-7xl">
          Prepare and <span class="text-[#e1ba7c]">present Bible passages.</span>
        </h1>
        <p class="mt-6 max-w-xl text-base leading-7 text-white/75 sm:text-lg sm:leading-8">
          BibleStage helps churches, individuals, groups, and organizations prepare Bible passages for study, teaching, worship, and presentations.
        </p>
        <div class="mt-9 flex flex-col gap-3 sm:flex-row">
          <RouterLink
            class="inline-flex items-center justify-center rounded-full bg-[#d2a35a] px-6 py-3 text-sm font-semibold text-ink transition hover:bg-[#e1ba7c]"
            to="/downloads"
          >
            Check download status
            <span class="ml-2" aria-hidden="true">→</span>
          </RouterLink>
          <a
            class="inline-flex items-center justify-center rounded-full border border-white/25 px-6 py-3 text-sm font-semibold text-white transition hover:border-white/50 hover:bg-white/5"
            href="#features"
          >
            Explore features
          </a>
        </div>
        <ul class="mt-9 flex flex-wrap gap-x-6 gap-y-2 text-xs font-medium text-white/65">
          <li>KJV-first</li>
          <li>For individuals and groups</li>
          <li>No paid access</li>
        </ul>
      </div>

      <figure class="relative mx-auto w-full max-w-xl lg:ml-auto">
        <div class="absolute -inset-5 rounded-[2rem] bg-[#d2a35a]/10 blur-2xl"></div>
        <div class="relative overflow-hidden rounded-2xl border border-white/10 bg-[#211e1a] shadow-2xl shadow-black/30">
          <div class="flex items-center justify-between gap-3 border-b border-white/10 px-4 py-3">
            <div class="flex items-center gap-2.5">
              <img class="size-7 object-contain" src="/BibleStage-Logo.png" alt="" />
              <span class="text-xs font-semibold tracking-wide text-white/80">BIBLESTAGE</span>
            </div>
            <span class="rounded-full border border-white/15 px-3 py-1 text-[10px] font-medium tracking-wide text-white/65">
              DEVELOPMENT PREVIEW
            </span>
          </div>
          <img
            class="block h-auto w-full"
            src="/docs/screenshots/bible-reader-kjv.png"
            alt="BibleStage desktop development preview showing the Bible reader with KJV John 3:16."
            width="1440"
            height="900"
          />
        </div>
        <figcaption class="relative mt-4 text-center text-xs text-white/55">
          BibleStage desktop preview · macOS browser capture
        </figcaption>
      </figure>
    </div>
  </section>
</template>

<script setup lang="ts">
import { RouterLink } from "vue-router";
</script>
