<script setup lang="ts">
import { getVersion } from "@tauri-apps/api/app";
import { isTauri } from "@tauri-apps/api/core";
import { computed, onMounted, ref } from "vue";
import {
  checkForUpdates,
  downloadAndInstallUpdate,
  restartToFinishUpdate,
  setAutomaticUpdateChecks,
  useAppUpdater,
} from "../updates/useAppUpdater";

const isDesktopApp = isTauri();
const appVersion = ref<string | null>(null);
const appVersionError = ref<string | null>(null);
const {
  automaticChecksEnabled,
  errorMessage,
  preferenceError,
  status,
  update,
} = useAppUpdater();

onMounted(() => {
  if (!isDesktopApp) return;

  void getVersion()
    .then((version) => {
      appVersion.value = version;
    })
    .catch((error: unknown) => {
      appVersionError.value =
        error instanceof Error ? error.message : String(error);
    });
});

const updateStatusLabel = computed(() => {
  switch (status.value) {
    case "checking":
      return "Checking for updates…";
    case "up-to-date":
      return "BibleStage is up to date.";
    case "unavailable":
      return "No update release is published yet. Check again later.";
    case "available":
      return `Version ${update.value?.version ?? ""} is available.`;
    case "downloading":
      return "Downloading update…";
    case "installing":
      return "Preparing the update…";
    case "ready-to-restart":
      return "The update is ready to apply.";
    case "error":
      return "The update check or installation failed.";
    default:
      return "Check for the latest BibleStage version.";
  }
});

function handleUpdateAction(): void {
  if (status.value === "ready-to-restart") {
    void restartToFinishUpdate();
  } else if (update.value && ["available", "error"].includes(status.value)) {
    void downloadAndInstallUpdate();
  } else {
    void checkForUpdates();
  }
}

function handleAutomaticChecksChange(event: Event): void {
  if (!(event.target instanceof HTMLInputElement)) return;
  setAutomaticUpdateChecks(event.target.checked);
}
</script>

<template>
  <section class="mx-auto max-w-4xl">
    <header class="mb-8">
      <p class="font-mono text-[9px] uppercase tracking-[0.2em] text-gold-light">About BibleStage</p>
      <h1 class="mt-2 font-display text-3xl font-medium tracking-tight sm:text-4xl">Built to serve</h1>
      <p class="mt-3 max-w-2xl text-sm leading-6 text-subtle">
        BibleStage is free-to-use desktop software from EKD Digital for churches, individuals, groups, and organizations to prepare and present Bible passages.
      </p>
    </header>

    <div class="grid gap-5 md:grid-cols-[1.2fr_1fr]">
      <article class="rounded-xl border border-white/10 bg-surface p-6">
        <div class="flex items-center gap-4">
          <img class="size-14 object-contain" src="/BibleStage-Logo.png" alt="BibleStage logo" />
          <div>
            <h2 class="font-display text-xl font-medium">EKD Digital</h2>
            <p class="mt-1 text-xs text-muted">Building a Better World Through KINGDOM Principles</p>
          </div>
        </div>
        <p class="mt-5 text-sm leading-6 text-subtle">
          EKD Digital is a Christian software company working to build technology that serves
          businesses and communities with excellence and KINGDOM principles.
        </p>
        <a
          class="mt-5 inline-flex rounded-md border border-white/15 px-3 py-2 text-xs font-semibold text-gold-light transition hover:border-gold/50 hover:bg-gold/5"
          href="https://ekddigital.com/about"
          target="_blank"
          rel="noreferrer"
        >
          Learn about EKD Digital
        </a>
      </article>

      <article class="rounded-xl border border-white/10 bg-surface p-6">
        <h2 class="font-display text-xl font-medium">Contact and support</h2>
        <p class="mt-2 text-sm leading-6 text-subtle">
          Questions, technical support, sponsorship or patronage enquiries:
        </p>
        <a
          class="mt-4 block text-sm font-semibold text-gold-light hover:text-gold"
          href="mailto:support@ekddigital.com?subject=BibleStage%20support"
        >
          support@ekddigital.com
        </a>
        <a
          class="mt-2 block text-sm text-subtle hover:text-text"
          href="https://wa.me/8618506832159"
          target="_blank"
          rel="noreferrer"
        >
          WhatsApp: +86 18506832159
        </a>
        <a class="mt-2 block text-sm text-subtle hover:text-text" href="tel:+231889233833">
          Phone: +231 889233833
        </a>
        <p class="mt-4 text-xs leading-5 text-muted">
          BibleStage does not process donations or payments. Contact EKD Digital to discuss ways to support the project.
        </p>
        <a
          class="mt-4 inline-flex text-xs font-semibold text-gold-light hover:text-gold"
          href="https://ekddigital.com/contact"
          target="_blank"
          rel="noreferrer"
        >
          EKD Digital contact page
        </a>
      </article>
    </div>

    <article v-if="isDesktopApp" class="mt-5 rounded-xl border border-white/10 bg-surface p-5 sm:p-6">
      <div class="flex flex-col gap-4 sm:flex-row sm:items-start sm:justify-between">
        <div>
          <h2 class="font-display text-xl font-medium">Software updates</h2>
          <p class="mt-2 text-sm leading-6 text-subtle">
            Choose whether BibleStage checks for updates automatically. After you approve an update, it downloads in the background; there is no separate installer file to open.
          </p>
          <p class="mt-2 text-xs text-muted">
            Installed version: <span class="font-mono text-text">{{ appVersion ?? "Loading…" }}</span>
          </p>
          <p v-if="appVersionError" class="mt-1 break-words text-xs text-danger" role="alert">
            Could not read the installed version: {{ appVersionError }}
          </p>
          <p class="mt-2 text-xs text-muted" role="status" aria-live="polite">
            {{ updateStatusLabel }}
          </p>
          <p v-if="preferenceError" class="mt-2 break-words text-xs leading-5 text-danger" role="alert">
            {{ preferenceError }}
          </p>
          <p v-if="status === 'error' && errorMessage" class="mt-2 break-words text-xs leading-5 text-danger" role="alert">
            {{ errorMessage }}
          </p>
        </div>
        <div class="flex shrink-0 flex-col gap-3 sm:items-end">
          <label class="inline-flex items-center gap-2 text-sm text-subtle">
            <input
              class="size-4 accent-gold"
              type="checkbox"
              :checked="automaticChecksEnabled === true"
              @change="handleAutomaticChecksChange"
            />
            Check automatically
          </label>
          <button
            class="rounded-md border border-white/15 px-3 py-2 text-xs font-semibold text-gold-light transition hover:border-gold/50 hover:bg-gold/5 disabled:cursor-not-allowed disabled:opacity-50"
            type="button"
            :disabled="['checking', 'downloading', 'installing'].includes(status)"
            @click="handleUpdateAction"
          >
            {{
              status === "available"
                ? "Install update"
                : status === "ready-to-restart"
                  ? "Restart to finish"
                  : status === "error" && update
                    ? "Retry update"
                    : status === "checking"
                      ? "Checking…"
                      : "Check for updates"
            }}
          </button>
        </div>
      </div>
    </article>

    <p class="mt-6 text-center text-xs text-muted">
      BibleStage is free to use and share under its Free Use and No-Resale License.
    </p>
    <p class="mt-1 text-center text-[10px] text-muted">
      The resale restriction makes this source-available, not OSI-approved open-source software.
    </p>
  </section>
</template>
