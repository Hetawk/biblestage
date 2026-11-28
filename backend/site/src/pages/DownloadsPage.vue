<script setup lang="ts">
import { computed } from "vue";
import { getPublicReleaseCatalog, releases } from "../data/releases";

const catalog = computed(() => getPublicReleaseCatalog(releases));
const platforms = ["Windows", "macOS", "Linux"] as const;
</script>

<template>
  <section class="mx-auto max-w-7xl px-5 py-16 sm:px-8 sm:py-24">
    <header class="max-w-3xl">
      <p class="text-xs font-bold uppercase tracking-[0.18em] text-gold-dark">Downloads</p>
      <h1 class="mt-4 font-display text-4xl leading-tight tracking-tight sm:text-6xl">Get BibleStage.</h1>
      <p class="mt-5 text-base leading-7 text-muted sm:text-lg">
        We are preparing the first desktop release. Installers will appear here only after they are built and verified.
      </p>
    </header>

    <div
      v-if="catalog.issues.length"
      class="mt-10 rounded-xl border border-red-300 bg-red-50 p-5 text-sm leading-6 text-red-900"
      role="alert"
    >
      Download details are being checked. No files are available until their release information is complete.
    </div>

    <div v-else-if="catalog.artifacts.length" class="mt-12 grid gap-5 md:grid-cols-3">
      <article
        v-for="platform in platforms"
        :key="platform"
        class="rounded-2xl border border-border bg-white/70 p-6"
      >
        <h2 class="font-display text-2xl">{{ platform }}</h2>
        <ul class="mt-5 space-y-4">
          <li
            v-for="artifact in catalog.artifacts.filter((item) => item.platform === platform)"
            :key="artifact.fileName"
            class="border-t border-border pt-4"
          >
            <p class="text-sm font-semibold">BibleStage {{ artifact.version }} · {{ artifact.architecture }}</p>
            <p class="mt-1 text-xs text-muted">{{ artifact.fileName }} · {{ artifact.sizeBytes.toLocaleString() }} bytes</p>
            <p class="mt-2 break-all font-mono text-[10px] leading-5 text-muted">SHA-256: {{ artifact.sha256 }}</p>
            <a
              class="mt-3 inline-flex text-sm font-semibold text-gold-dark underline underline-offset-4"
              :href="artifact.url"
              :download="artifact.fileName"
            >
              Download verified release
            </a>
          </li>
        </ul>
      </article>
    </div>

    <div v-else class="mt-12 grid gap-4 md:grid-cols-3">
      <article
        v-for="platform in platforms"
        :key="platform"
        class="rounded-2xl border border-border bg-white/60 p-6"
      >
        <p class="text-xs font-bold uppercase tracking-[0.16em] text-muted">Planned platform</p>
        <h2 class="mt-3 font-display text-2xl">{{ platform }}</h2>
        <p class="mt-3 text-sm leading-6 text-muted">The installer is not available yet. Check back when a verified release is published.</p>
        <span class="mt-5 inline-flex rounded-full bg-paper-deep px-3 py-1.5 text-xs font-semibold text-muted">
          Coming soon
        </span>
      </article>
    </div>

    <aside class="mt-10 rounded-2xl border border-border bg-paper-deep p-6 sm:p-8">
      <h2 class="font-display text-2xl">About Bible text packages</h2>
      <p class="mt-3 max-w-4xl text-sm leading-6 text-muted">
        Bible text downloads are separate from the BibleStage application. A translation will be offered only when the exact edition's redistribution rights are confirmed. Provider access alone does not grant permission to redistribute text.
      </p>
    </aside>
    <p class="mt-5 text-xs leading-5 text-muted">
      Windows 10/11, macOS, and mainstream Linux are planned desktop targets. Exact minimum system requirements will be published with the first verified installer.
    </p>
  </section>
</template>
