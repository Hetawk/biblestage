<script setup lang="ts">
import { RouterLink } from "vue-router";
import { computed, onMounted, ref } from "vue";
import {
  detectDownloadArchitecture,
  detectDownloadPlatform,
  type DownloadArchitecture,
  type DownloadPlatform,
  type UserAgentArchitectureHints,
} from "../data/downloadPlatform";
import { getPublicReleaseCatalog, releases, type PublicArtifact } from "../data/releases";

interface NavigatorWithArchitectureHints extends Navigator {
  userAgentData?: UserAgentArchitectureHints;
}

const catalog = computed(() => getPublicReleaseCatalog(releases));
const latestRelease = computed(() => catalog.value.releases[0] ?? null);
const detectedPlatform = ref<DownloadPlatform | null>(null);
const detectedMacArchitecture = ref<DownloadArchitecture | null>(null);
const detectedLinuxArchitecture = ref<DownloadArchitecture | null>(null);
const selectedPlatform = ref<DownloadPlatform | null>(null);
const selectedMacArchitecture = ref<DownloadArchitecture>("arm64");
const selectedLinuxArchitecture = ref<DownloadArchitecture>("x64");
const availablePlatforms = computed(() => {
  const platforms: DownloadPlatform[] = [];

  for (const artifact of latestRelease.value?.artifacts ?? []) {
    if (!platforms.includes(artifact.platform)) {
      platforms.push(artifact.platform);
    }
  }

  return platforms;
});
const macArtifacts = computed(
  () => latestRelease.value?.artifacts.filter((artifact) => artifact.platform === "macOS") ?? [],
);
const selectedArtifact = computed(() => {
  if (selectedPlatform.value === "Windows") {
    return latestRelease.value?.artifacts.find((artifact) => artifact.platform === "Windows") ?? null;
  }
  if (selectedPlatform.value === "macOS") {
    return macArtifacts.value.find((artifact) =>
      matchesArchitecture(artifact, selectedMacArchitecture.value),
    ) ?? null;
  }
  if (selectedPlatform.value === "Linux") {
    return latestRelease.value?.artifacts.find((artifact) =>
      artifact.platform === "Linux" &&
      matchesArchitecture(artifact, selectedLinuxArchitecture.value),
    ) ?? null;
  }
  return null;
});
const otherReleases = computed(() => catalog.value.releases.slice(1));

onMounted(() => {
  const navigatorWithHints = navigator as NavigatorWithArchitectureHints;
  detectedPlatform.value = detectDownloadPlatform(navigator.userAgent);
  const platform = detectedPlatform.value;
  if (platform && availablePlatforms.value.includes(platform)) {
    selectedPlatform.value = platform;
  }

  void detectDownloadArchitecture(navigatorWithHints.userAgentData).then((architecture) => {
    if (architecture && detectedPlatform.value === "macOS") {
      detectedMacArchitecture.value = architecture;
      selectedMacArchitecture.value = architecture;
    } else if (architecture && detectedPlatform.value === "Linux") {
      detectedLinuxArchitecture.value = architecture;
      selectedLinuxArchitecture.value = architecture;
    }
  });
});

function matchesArchitecture(
  artifact: PublicArtifact,
  architecture: DownloadArchitecture,
): boolean {
  const value = artifact.architecture.toLowerCase();
  return architecture === "arm64"
    ? value === "arm64" || value === "aarch64"
    : value === "x64" || value === "x86_64";
}

function formatSize(sizeBytes: number): string {
  return `${(sizeBytes / 1_000_000).toFixed(1)} MB`;
}

function formatReleaseDate(releasedAt: string): string {
  return new Intl.DateTimeFormat(undefined, {
    year: "numeric",
    month: "short",
    day: "numeric",
  }).format(new Date(releasedAt));
}

function releaseNotesUrl(version: string): string {
  return `https://github.com/Hetawk/biblestage/releases/tag/v${version}`;
}

function platformLabel(platform: DownloadPlatform): string {
  return platform;
}

function downloadTargetLabel(): string {
  if (selectedPlatform.value === "macOS") {
    return selectedMacArchitecture.value === "arm64" ? "Apple Silicon Mac" : "Intel Mac";
  }
  if (selectedPlatform.value === "Linux") {
    return `Linux ${selectedLinuxArchitecture.value === "arm64" ? "ARM64" : "x64"} AppImage`;
  }
  return "Windows x64";
}
</script>

<template>
  <div class="mx-auto max-w-7xl px-5 pb-16 pt-8 sm:px-8 sm:pb-24 sm:pt-12">
    <nav class="mb-6 flex items-center gap-2 text-xs text-muted" aria-label="Breadcrumb">
      <RouterLink class="transition hover:text-ink" to="/">Home</RouterLink>
      <span aria-hidden="true">/</span>
      <span class="font-medium text-ink" aria-current="page">Downloads</span>
    </nav>

    <div
      v-if="catalog.issues.length && !latestRelease"
      class="rounded-xl border border-red-300 bg-red-50 p-5 text-sm leading-6 text-red-900"
      role="alert"
    >
      Download information could not be verified. Please try again later.
    </div>

    <section
      v-else-if="latestRelease"
      class="grid overflow-hidden rounded-3xl border border-border bg-white shadow-xl shadow-ink/5 lg:grid-cols-[1.02fr_0.98fr]"
      aria-labelledby="download-title"
    >
      <figure class="relative flex min-h-72 items-center justify-center overflow-hidden bg-[#211d18] p-5 sm:min-h-[30rem] sm:p-8">
        <div class="absolute inset-0 bg-[radial-gradient(ellipse_at_55%_20%,rgb(177_122_46_/_22%),transparent_55%)]" />
        <img
          class="relative max-h-[34rem] w-full rounded-xl border border-white/10 object-contain shadow-2xl shadow-black/30"
          src="/docs/screenshots/bible-reader-kjv.webp"
          fetchpriority="high"
          alt="BibleStage desktop workspace showing Bible passage preparation and presentation."
          width="1440"
          height="900"
        />
        <figcaption class="sr-only">BibleStage desktop app</figcaption>
      </figure>

      <div class="flex flex-col justify-center p-6 sm:p-9 lg:p-10">
        <div class="flex flex-wrap items-center gap-2">
          <span class="rounded-full bg-gold/10 px-3 py-1 text-[10px] font-bold uppercase tracking-[0.16em] text-gold-dark">
            Latest release
          </span>
          <span class="font-mono text-xs text-muted">v{{ latestRelease.version }}</span>
        </div>
        <p class="mt-4 text-sm font-medium text-muted">
          Released {{ formatReleaseDate(latestRelease.releasedAt) }}
          <a
            class="ml-2 font-semibold text-gold-dark underline decoration-gold/50 underline-offset-4 hover:decoration-gold-dark"
            :href="releaseNotesUrl(latestRelease.version)"
            target="_blank"
            rel="noreferrer"
          >
            Release notes
          </a>
        </p>
        <h1 id="download-title" class="mt-2 font-display text-4xl leading-tight tracking-tight sm:text-5xl">
          Get BibleStage for {{ selectedPlatform ?? "your desktop" }}.
        </h1>
        <p class="mt-4 max-w-xl text-sm leading-6 text-muted sm:text-base sm:leading-7">
          Prepare Bible passages for study, teaching, worship, and projection with a focused desktop workspace.
          Free to use on macOS, Windows, and Linux.
        </p>

        <RouterLink
          class="mt-3 inline-flex items-center gap-2 text-sm font-semibold text-gold-dark underline decoration-gold/50 underline-offset-4 transition hover:decoration-gold-dark focus-visible:rounded-sm focus-visible:outline-2 focus-visible:outline-offset-4 focus-visible:outline-gold-dark"
          to="/docs"
        >
          Learn how to use BibleStage
          <span aria-hidden="true">→</span>
        </RouterLink>

        <div class="mt-5">
          <p class="text-xs font-bold uppercase tracking-[0.14em] text-gold-dark">
            Choose your operating system
          </p>
          <div class="mt-3 flex flex-wrap gap-2" role="group" aria-label="Choose operating system">
            <button
              v-for="platform in availablePlatforms"
              :key="platform"
              class="inline-flex min-h-11 items-center gap-2 rounded-lg border px-4 py-2.5 text-sm font-semibold transition focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-gold-dark"
              :class="selectedPlatform === platform
                ? 'border-gold bg-gold text-ink shadow-sm'
                : 'border-border bg-white text-ink hover:border-gold/60 hover:bg-paper'"
              type="button"
              :aria-pressed="selectedPlatform === platform"
              @click="selectedPlatform = platform"
            >
              <svg
                v-if="platform === 'macOS'"
                class="h-4 w-4 shrink-0 fill-current"
                viewBox="0 0 24 24"
                aria-hidden="true"
              >
                <path d="M5 3.5h14a1.5 1.5 0 0 1 1.5 1.5v10a1.5 1.5 0 0 1-1.5 1.5H5A1.5 1.5 0 0 1 3.5 15V5A1.5 1.5 0 0 1 5 3.5Zm-2.5 15h19l-1.4 2H3.9l-1.4-2Z" />
              </svg>
              <svg
                v-else-if="platform === 'Windows'"
                class="h-4 w-4 shrink-0 fill-current"
                viewBox="0 0 24 24"
                aria-hidden="true"
              >
                <path d="M3 5.2 10.1 4v7H3V5.2Zm8.7-1.5L21 2v9h-9.3V3.7ZM3 12.5h7.1v7L3 18.3v-5.8Zm8.7 0H21v9.1l-9.3-1.5v-7.6Z" />
              </svg>
              <svg
                v-else
                class="h-4 w-4 shrink-0 fill-none stroke-current"
                viewBox="0 0 24 24"
                stroke-width="1.8"
                stroke-linecap="round"
                stroke-linejoin="round"
                aria-hidden="true"
              >
                <rect x="3" y="4" width="18" height="16" rx="2" />
                <path d="m7 9 3 3-3 3m6 0h4" />
              </svg>
              {{ platformLabel(platform) }}
              <span
                v-if="detectedPlatform === platform"
                class="rounded-full bg-white/70 px-2 py-0.5 text-[9px] font-bold uppercase tracking-wide text-gold-dark"
              >
                For this device
              </span>
            </button>
          </div>
          <p v-if="detectedPlatform && selectedPlatform === detectedPlatform" class="mt-2 text-xs leading-5 text-muted">
            {{ detectedPlatform }} is recommended based on your browser. No download starts until you choose an installer.
          </p>
          <p v-else-if="detectedPlatform && selectedPlatform" class="mt-2 text-xs leading-5 text-muted">
            Your device appears to use {{ detectedPlatform }}. You selected {{ selectedPlatform }} instead.
          </p>
          <p v-else-if="detectedPlatform" class="mt-2 text-xs leading-5 text-muted">
            Your device appears to use {{ detectedPlatform }}. Choose an installer to continue.
          </p>
          <p v-else class="mt-2 text-xs leading-5 text-muted">
            Select the operating system you want to install BibleStage on.
          </p>
        </div>

        <div v-if="selectedPlatform === 'macOS'" class="mt-6">
          <p class="text-xs font-bold uppercase tracking-[0.14em] text-gold-dark">
            Select your Mac processor
          </p>
          <div class="mt-3 grid grid-cols-2 gap-2" role="group" aria-label="Choose Mac processor">
            <button
              class="rounded-lg border px-3 py-3 text-left transition focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-gold-dark"
              :class="selectedMacArchitecture === 'arm64'
                ? 'border-gold bg-gold/10'
                : 'border-border hover:border-gold/50'"
              type="button"
              :aria-pressed="selectedMacArchitecture === 'arm64'"
              @click="selectedMacArchitecture = 'arm64'"
            >
              <span class="block text-sm font-semibold">Apple Silicon</span>
              <span class="mt-1 block text-xs text-muted">M-series chips</span>
              <span
                v-if="detectedMacArchitecture === 'arm64'"
                class="mt-2 inline-block text-[10px] font-bold uppercase tracking-wide text-gold-dark"
              >
                Detected
              </span>
            </button>
            <button
              class="rounded-lg border px-3 py-3 text-left transition focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-gold-dark"
              :class="selectedMacArchitecture === 'x64'
                ? 'border-gold bg-gold/10'
                : 'border-border hover:border-gold/50'"
              type="button"
              :aria-pressed="selectedMacArchitecture === 'x64'"
              @click="selectedMacArchitecture = 'x64'"
            >
              <span class="block text-sm font-semibold">Intel</span>
              <span class="mt-1 block text-xs text-muted">Intel processors</span>
              <span
                v-if="detectedMacArchitecture === 'x64'"
                class="mt-2 inline-block text-[10px] font-bold uppercase tracking-wide text-gold-dark"
              >
                Detected
              </span>
            </button>
          </div>
          <p v-if="!detectedMacArchitecture" class="mt-2 text-xs leading-5 text-muted">
            Not sure? On your Mac, open Apple menu → About This Mac to check whether it has an Apple or Intel chip.
          </p>
        </div>

        <div v-else-if="selectedPlatform === 'Linux'" class="mt-6">
          <p class="text-xs font-bold uppercase tracking-[0.14em] text-gold-dark">
            Select your Linux processor
          </p>
          <div class="mt-3 grid grid-cols-2 gap-2" role="group" aria-label="Choose Linux processor">
            <button
              class="rounded-lg border px-3 py-3 text-left transition focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-gold-dark"
              :class="selectedLinuxArchitecture === 'x64'
                ? 'border-gold bg-gold/10'
                : 'border-border hover:border-gold/50'"
              type="button"
              :aria-pressed="selectedLinuxArchitecture === 'x64'"
              @click="selectedLinuxArchitecture = 'x64'"
            >
              <span class="block text-sm font-semibold">x64</span>
              <span class="mt-1 block text-xs text-muted">Most desktop PCs</span>
              <span
                v-if="detectedLinuxArchitecture === 'x64'"
                class="mt-2 inline-block text-[10px] font-bold uppercase tracking-wide text-gold-dark"
              >
                Detected
              </span>
            </button>
            <button
              class="rounded-lg border px-3 py-3 text-left transition focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-gold-dark"
              :class="selectedLinuxArchitecture === 'arm64'
                ? 'border-gold bg-gold/10'
                : 'border-border hover:border-gold/50'"
              type="button"
              :aria-pressed="selectedLinuxArchitecture === 'arm64'"
              @click="selectedLinuxArchitecture = 'arm64'"
            >
              <span class="block text-sm font-semibold">ARM64</span>
              <span class="mt-1 block text-xs text-muted">64-bit ARM devices</span>
              <span
                v-if="detectedLinuxArchitecture === 'arm64'"
                class="mt-2 inline-block text-[10px] font-bold uppercase tracking-wide text-gold-dark"
              >
                Detected
              </span>
            </button>
          </div>
          <p v-if="!detectedLinuxArchitecture" class="mt-2 text-xs leading-5 text-muted">
            Choose the processor architecture used by your Linux device.
          </p>
        </div>

        <div v-if="selectedArtifact" class="mt-6 border-t border-border pt-5">
          <div class="flex flex-wrap items-center justify-between gap-2">
            <p class="text-sm font-semibold">
              {{ selectedArtifact.fileName }}
            </p>
            <span class="rounded-full bg-paper-deep px-2.5 py-1 text-xs font-medium text-muted">
              {{ formatSize(selectedArtifact.sizeBytes) }}
            </span>
          </div>
          <a
            class="mt-4 inline-flex min-h-12 w-full items-center justify-center gap-2 rounded-lg bg-gold px-6 py-3 text-sm font-bold text-ink transition hover:bg-gold-light focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-gold-dark sm:w-auto"
            :href="selectedArtifact.url"
            :download="selectedArtifact.fileName"
          >
            Download for {{ downloadTargetLabel() }}
            <span aria-hidden="true">↓</span>
          </a>
          <p
            v-if="selectedPlatform === 'macOS' || selectedPlatform === 'Windows'"
            class="mt-3 text-xs leading-5 text-muted"
          >
            These installers are not yet platform-signed, so macOS or Windows may show a security warning.
          </p>
          <p v-if="selectedPlatform === 'Linux'" class="mt-3 text-xs leading-5 text-muted">
            Make the downloaded AppImage executable before opening it. Signed in-app updates are supported.
          </p>
          <details class="mt-4 text-xs text-muted">
            <summary class="cursor-pointer font-semibold hover:text-ink">Verify this download</summary>
            <p class="mt-2 break-all font-mono leading-5">SHA-256: {{ selectedArtifact.sha256 }}</p>
          </details>
        </div>

        <p v-else-if="selectedPlatform" class="mt-6 rounded-lg border border-border bg-paper p-4 text-sm leading-6 text-muted" role="status">
          This processor build is not included in the latest release. Choose another available processor or operating system.
        </p>
        <p v-else class="mt-6 rounded-lg border border-border bg-paper p-4 text-sm leading-6 text-muted" role="status">
          Choose macOS, Windows, or Linux above to view the matching download.
        </p>
      </div>
    </section>
    <p
      v-else
      class="rounded-xl border border-border bg-white/70 p-5 text-sm leading-6 text-muted"
      role="status"
    >
      The installers are currently unavailable. Please try again later.
    </p>

    <section v-if="otherReleases.length" class="mt-12">
      <h2 class="font-display text-2xl">Previous releases</h2>
      <p class="mt-2 text-sm leading-6 text-muted">
        Need an earlier version? Choose it below.
      </p>
      <div class="mt-4 divide-y divide-border rounded-xl border border-border bg-white/70">
        <details
          v-for="release in otherReleases"
          :key="release.version"
          class="group px-4 sm:px-5"
        >
          <summary class="flex cursor-pointer list-none flex-wrap items-center justify-between gap-2 py-4 font-semibold marker:hidden">
            <span class="font-display text-lg">BibleStage {{ release.version }}</span>
            <span class="text-xs font-normal text-muted">{{ formatReleaseDate(release.releasedAt) }}</span>
          </summary>
          <ul class="grid gap-3 pb-5 sm:grid-cols-2">
            <li
              v-for="artifact in release.artifacts"
              :key="artifact.fileName"
              class="rounded-lg border border-border bg-paper p-4"
            >
              <p class="text-sm font-semibold">{{ artifact.fileName }}</p>
              <p class="mt-1 text-xs text-muted">{{ artifact.platform }} · {{ formatSize(artifact.sizeBytes) }}</p>
              <a
                class="mt-3 inline-flex text-sm font-semibold text-gold-dark underline decoration-gold/50 underline-offset-4 hover:decoration-gold-dark"
                :href="artifact.url"
                :download="artifact.fileName"
              >
                Download
              </a>
              <details class="mt-2 text-xs text-muted">
                <summary class="cursor-pointer font-semibold">SHA-256</summary>
                <p class="mt-1 break-all font-mono leading-5">{{ artifact.sha256 }}</p>
              </details>
            </li>
          </ul>
        </details>
      </div>
    </section>

    <details class="mt-10 rounded-xl border border-border bg-white/50 px-4 py-3 text-sm text-muted">
      <summary class="cursor-pointer font-semibold text-ink">
        About Bible text packages
      </summary>
      <p class="mt-2 max-w-4xl leading-6">
        Bible text downloads are separate from the BibleStage application. A translation will be offered only when the exact edition's redistribution rights are confirmed. Provider access alone does not grant permission to redistribute text.
      </p>
    </details>
  </div>
</template>
