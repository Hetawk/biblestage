<script setup lang="ts">
import { computed, onMounted, ref } from "vue";
import { detectDownloadPlatform, type DownloadPlatform } from "../data/downloadPlatform";
import { getPublicReleaseCatalog, releases, type PublicArtifact } from "../data/releases";

const catalog = computed(() => getPublicReleaseCatalog(releases));
const detectedPlatform = ref<DownloadPlatform | null>(null);

onMounted(() => {
  detectedPlatform.value = detectDownloadPlatform(navigator.userAgent);
});

const platformGroups = computed(() =>
  [
    {
      platform: "macOS",
      title: "macOS installers",
      description: "Choose the build for your Mac's processor to keep the download smaller.",
      artifacts: catalog.value.artifacts.filter((artifact) => artifact.platform === "macOS"),
    },
    {
      platform: "Windows",
      title: "Windows 64-bit installer",
      description: "For 64-bit Windows computers.",
      artifacts: catalog.value.artifacts.filter((artifact) => artifact.platform === "Windows"),
    },
  ]
    .filter((group) => group.artifacts.length > 0)
    .map((group) => ({
      ...group,
      recommended: group.platform === detectedPlatform.value,
    }))
    .sort((left, right) => Number(right.recommended) - Number(left.recommended)),
);

function downloadTarget(artifact: PublicArtifact): string {
  if (artifact.platform === "macOS") {
    if (artifact.architecture === "arm64" || artifact.architecture === "aarch64") {
      return "Apple Silicon Mac";
    }
    if (artifact.architecture === "x64" || artifact.architecture === "x86_64") {
      return "Intel Mac";
    }
    return "macOS";
  }
  return artifact.architecture === "arm64" ? "Windows ARM64" : "Windows x64";
}
</script>

<template>
  <section class="mx-auto max-w-7xl px-5 py-16 sm:px-8 sm:py-24">
    <header class="max-w-3xl">
      <p class="text-xs font-bold uppercase tracking-[0.18em] text-gold-dark">Downloads</p>
      <h1 class="mt-4 font-display text-4xl leading-tight tracking-tight sm:text-6xl">
        Get BibleStage for macOS and Windows.
      </h1>
      <p class="mt-5 text-base leading-7 text-muted sm:text-lg">
        Choose the desktop installer for your computer.
      </p>
      <p class="mt-2 text-sm leading-6 text-muted">
        We highlight the matching operating system; no download starts until you choose it.
      </p>
    </header>

    <div
      v-if="catalog.issues.length"
      class="mt-10 max-w-3xl rounded-xl border border-red-300 bg-red-50 p-5 text-sm leading-6 text-red-900"
      role="alert"
    >
      Download information could not be verified. Please try again later.
    </div>

    <div v-else-if="platformGroups.length" class="mt-12 grid max-w-5xl gap-5 md:grid-cols-2">
      <article
        v-for="group in platformGroups"
        :key="group.platform"
        class="rounded-2xl border bg-white/70 p-6 sm:p-8"
        :class="group.recommended ? 'border-gold ring-1 ring-gold/30' : 'border-border'"
      >
        <p class="flex flex-wrap items-center gap-2 text-xs font-bold uppercase tracking-[0.16em] text-gold-dark">
          {{ group.title }}
          <span
            v-if="group.recommended"
            class="rounded-full bg-gold/15 px-2 py-1 text-[10px] tracking-normal"
          >
            Recommended for this device
          </span>
        </p>
        <h2 class="mt-3 font-display text-3xl">BibleStage {{ group.artifacts[0]?.version }}</h2>
        <p class="mt-2 text-sm leading-6 text-muted">
          {{ group.description }}
        </p>
        <div
          v-for="artifact in group.artifacts"
          :key="artifact.fileName"
          class="mt-5 border-t border-border pt-4"
        >
          <p class="text-sm text-muted">
            {{ artifact.fileName }} · {{ (artifact.sizeBytes / 1024 / 1024).toFixed(1) }} MB
          </p>
          <details class="mt-3 text-xs text-muted">
            <summary class="cursor-pointer font-semibold">Verify download</summary>
            <p class="mt-2 break-all font-mono leading-5">SHA-256: {{ artifact.sha256 }}</p>
          </details>
          <a
            class="mt-4 inline-flex items-center justify-center rounded-full bg-gold px-6 py-3 text-sm font-semibold text-ink transition hover:bg-gold-light"
            :href="artifact.url"
            :download="artifact.fileName"
          >
            Download for {{ downloadTarget(artifact) }}
          </a>
        </div>
      </article>
    </div>

    <p
      v-else
      class="mt-10 max-w-3xl rounded-xl border border-border bg-white/60 p-5 text-sm leading-6 text-muted"
      role="status"
    >
      The installers are currently unavailable. Please try again later.
    </p>

    <details class="mt-8 max-w-5xl text-sm leading-6 text-muted">
      <summary class="cursor-pointer font-semibold">Installation and verification notes</summary>
      <p class="mt-2">
        The desktop installers are not code-signed. Windows or macOS may show a security prompt.
        Each download includes a SHA-256 checksum so you can verify the file before installing.
      </p>
    </details>

    <aside class="mt-10 rounded-2xl border border-border bg-paper-deep p-6 sm:p-8">
      <h2 class="font-display text-2xl">About Bible text packages</h2>
      <p class="mt-3 max-w-4xl text-sm leading-6 text-muted">
        Bible text downloads are separate from the BibleStage application. A translation will be offered only when the exact edition's redistribution rights are confirmed. Provider access alone does not grant permission to redistribute text.
      </p>
    </aside>
  </section>
</template>
