<template>
  <section class="hero-art relative isolate overflow-hidden text-white">
    <div class="relative mx-auto grid max-w-7xl items-center gap-14 px-5 py-20 sm:px-8 sm:py-28 lg:grid-cols-[1fr_0.9fr] lg:gap-20 lg:py-32">
      <div>
        <p class="inline-flex items-center gap-2 rounded-full border border-white/15 bg-white/5 px-3 py-1.5 text-xs font-medium text-white/85">
          <span class="size-1.5 rounded-full bg-[#d2a35a]"></span>
          In active development · Free to use
        </p>
        <h1 class="mt-7 max-w-2xl font-display text-5xl leading-[1.04] font-medium tracking-tight sm:text-6xl lg:text-7xl">
          Scripture, <span class="text-[#e1ba7c]">shared clearly.</span>
        </h1>
        <p class="mt-6 max-w-xl text-base leading-7 text-white/75 sm:text-lg sm:leading-8">
          BibleStage is a desktop workspace for preparing and presenting Bible passages with clarity, confidence, and room to focus on the message.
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
            Explore BibleStage
          </a>
        </div>
        <ul class="mt-9 flex flex-wrap gap-x-6 gap-y-2 text-xs font-medium text-white/65">
          <li>KJV-first</li>
          <li>Designed for church teams</li>
          <li>No paid access</li>
        </ul>
      </div>

      <div class="relative mx-auto w-full max-w-xl lg:ml-auto">
        <div class="absolute -inset-5 rounded-[2rem] bg-[#d2a35a]/10 blur-2xl"></div>
        <div class="scripture-art relative rounded-2xl border border-white/10 p-6 shadow-2xl shadow-black/30 sm:p-9">
          <div class="flex items-center justify-between border-b border-white/10 pb-5">
            <div class="flex items-center gap-3">
              <img class="size-9 object-contain" src="/BibleStage-Logo.png" alt="" />
              <span class="text-xs font-semibold tracking-wide text-white/80">BIBLESTAGE</span>
            </div>
            <span class="rounded-full border border-white/15 px-3 py-1 text-[10px] font-medium tracking-wide text-white/65">
              PRESENTATION VIEW
            </span>
          </div>
          <div class="flex min-h-64 flex-col justify-center py-9 text-center sm:min-h-72">
            <p class="font-display text-3xl leading-tight tracking-tight text-white sm:text-4xl">
              The Lord is my shepherd;
            </p>
            <p class="mt-3 font-display text-3xl leading-tight tracking-tight text-white sm:text-4xl">
              I shall not want.
            </p>
            <p class="mt-7 text-xs font-semibold tracking-[0.2em] text-[#e1ba7c]">PSALM 23:1 · KJV</p>
          </div>
          <div class="flex items-center justify-between border-t border-white/10 pt-4 text-[10px] text-white/45">
            <span>Clear text · Calm design</span>
            <span>01 / 01</span>
          </div>
        </div>
        <p class="relative mt-4 text-center text-xs text-white/45">
          A concept preview of the presentation experience
        </p>
      </div>
    </div>
  </section>
</template>

<script setup lang="ts">
import { RouterLink } from "vue-router";
</script>
