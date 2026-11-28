<script setup lang="ts">
import { onMounted, ref } from "vue";
import {
  installBiblePackage,
  isDesktopApp,
  listBiblePackages,
} from "../../services/bibleLibrary";
import type { BiblePackageSummary } from "../../types/bible";

const packages = ref<BiblePackageSummary[]>([]);
const territorialAcknowledgements = ref<Record<string, boolean>>({});
const loading = ref(false);
const installingId = ref("");
const errorMessage = ref("");

async function refreshPackages(): Promise<void> {
  if (!isDesktopApp()) return;
  loading.value = true;
  errorMessage.value = "";
  try {
    packages.value = await listBiblePackages();
  } catch (error) {
    errorMessage.value = error instanceof Error ? error.message : "Could not load the offline Bible library.";
  } finally {
    loading.value = false;
  }
}

async function install(packageInfo: BiblePackageSummary): Promise<void> {
  installingId.value = packageInfo.id;
  errorMessage.value = "";
  try {
    await installBiblePackage(
      packageInfo.id,
      territorialAcknowledgements.value[packageInfo.id] === true,
    );
    await refreshPackages();
  } catch (error) {
    errorMessage.value = error instanceof Error ? error.message : "The Bible package could not be installed.";
  } finally {
    installingId.value = "";
  }
}

function packageSize(packageInfo: BiblePackageSummary): string {
  const bytes = packageInfo.packageSizeBytes ?? packageInfo.estimatedDownloadSizeBytes;
  const prefix = packageInfo.packageSizeBytes === null ? "Approx. " : "";
  return `${prefix}${(bytes / 1_000_000).toFixed(1)} MB`;
}

onMounted(refreshPackages);
</script>

<template>
  <div class="mx-auto max-w-5xl">
    <header class="mb-7">
      <p class="font-mono text-[9px] uppercase tracking-[0.2em] text-gold-light">Offline library</p>
      <h1 class="mt-2 font-display text-3xl font-medium tracking-tight sm:text-4xl">Bible Library</h1>
      <p class="mt-2 max-w-2xl text-sm leading-6 text-subtle">
        Download and install rights-cleared Bible packages for reading without an internet connection.
        Installed text stays in the local SQLite library on this device.
      </p>
    </header>

    <section class="rounded-xl border border-white/10 bg-surface p-5 sm:p-6">
      <div class="flex flex-wrap items-start justify-between gap-3">
        <div>
          <h2 class="font-display text-xl font-medium">Available packages</h2>
          <p class="mt-1 text-xs leading-5 text-muted">
            Copyrighted translations remain online-only or require a separate licence.
          </p>
        </div>
        <button
          v-if="isDesktopApp()"
          class="rounded-md border border-white/15 px-3 py-2 text-xs font-medium text-subtle transition hover:border-gold/50 hover:text-text disabled:opacity-60"
          type="button"
          :disabled="loading"
          @click="refreshPackages"
        >
          {{ loading ? "Checking…" : "Refresh" }}
        </button>
      </div>

      <div
        v-if="!isDesktopApp()"
        class="mt-5 rounded-lg border border-gold/20 bg-gold/5 p-4 text-sm leading-6 text-subtle"
        role="status"
      >
        Install and offline reading require the BibleStage macOS desktop app. The browser app cannot access
        the device's local Bible library.
      </div>

      <div v-else-if="loading && packages.length === 0" class="mt-5 text-sm text-muted" role="status">
        Loading package catalogue…
      </div>

      <div v-else class="mt-5 grid gap-3 lg:grid-cols-2">
        <article
          v-for="packageInfo in packages"
          :key="packageInfo.id"
          class="rounded-lg border border-white/10 bg-ink/50 p-4"
        >
          <div class="flex items-start justify-between gap-3">
            <div class="min-w-0">
              <p class="font-mono text-[10px] uppercase tracking-wider text-gold-light">
                {{ packageInfo.abbreviation }}
              </p>
              <h3 class="mt-1 font-display text-lg font-medium">{{ packageInfo.name }}</h3>
            </div>
            <span
              class="shrink-0 rounded border px-2 py-1 font-mono text-[9px] uppercase tracking-wider"
              :class="packageInfo.installed
                ? 'border-green/30 bg-green/10 text-green'
                : 'border-white/15 text-muted'"
            >
              {{ packageInfo.installed ? "Installed" : "Available" }}
            </span>
          </div>

          <p class="mt-3 text-xs leading-5 text-subtle">{{ packageInfo.licenseSummary }}</p>
          <p v-if="packageInfo.territorialNotice" class="mt-2 text-xs leading-5 text-gold-light">
            {{ packageInfo.territorialNotice }}
          </p>
          <p v-if="packageInfo.statusMessage" class="mt-2 text-xs text-danger" role="status">
            {{ packageInfo.statusMessage }}
          </p>

          <div class="mt-3 flex flex-wrap items-center justify-between gap-2 border-t border-white/10 pt-3">
            <span class="font-mono text-[10px] text-muted">
              {{ packageInfo.version }} · {{ packageSize(packageInfo) }}
            </span>
            <a
              class="text-[10px] font-medium text-gold-light underline decoration-gold/30 underline-offset-2 hover:decoration-gold"
              :href="packageInfo.licenseUrl"
              target="_blank"
              rel="noreferrer"
            >
              Source and licence
            </a>
          </div>

          <label
            v-if="packageInfo.requiresTerritorialConfirmation && !packageInfo.installed"
            class="mt-3 flex items-start gap-2 text-[11px] leading-5 text-subtle"
          >
            <input
              v-model="territorialAcknowledgements[packageInfo.id]"
              class="mt-1 accent-gold"
              type="checkbox"
            />
            <span>I have confirmed this edition is lawful to download and use in my territory.</span>
          </label>

          <button
            class="mt-4 w-full rounded-md px-3 py-2.5 text-xs font-semibold transition disabled:cursor-not-allowed disabled:opacity-55"
            :class="packageInfo.installed
              ? 'border border-white/15 text-muted'
              : 'bg-gold text-ink hover:bg-gold-light'"
            type="button"
            :disabled="packageInfo.installed
              || installingId !== ''
              || (packageInfo.requiresTerritorialConfirmation && !territorialAcknowledgements[packageInfo.id])"
            @click="install(packageInfo)"
          >
            {{ installingId === packageInfo.id ? "Downloading and installing…" : packageInfo.installed ? "Installed" : "Download and install" }}
          </button>
        </article>
      </div>

      <p v-if="errorMessage" class="mt-4 rounded-md border border-danger/30 bg-danger/10 p-3 text-xs leading-5 text-text" role="alert">
        {{ errorMessage }}
      </p>
    </section>
  </div>
</template>
