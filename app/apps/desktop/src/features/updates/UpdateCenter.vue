<script setup lang="ts">
import {
  checkForUpdates,
  dismissUpdateNotice,
  downloadAndInstallUpdate,
  restartToFinishUpdate,
  setAutomaticUpdateChecks,
  useAppUpdater,
} from "./useAppUpdater";

const {
  downloadProgress,
  errorMessage,
  needsInitialChoice,
  noticeVisible,
  preferenceError,
  status,
  update,
} = useAppUpdater();

function handleNoticeAction(): void {
  if (status.value === "ready-to-restart") {
    void restartToFinishUpdate();
  } else if (update.value) {
    void downloadAndInstallUpdate();
  } else {
    void checkForUpdates();
  }
}
</script>

<template>
  <div
    v-if="needsInitialChoice"
    class="fixed inset-0 z-[70] grid place-items-center bg-black/70 p-4 backdrop-blur-sm"
  >
    <section
      class="w-full max-w-md rounded-2xl border border-white/15 bg-surface p-6 shadow-2xl shadow-black/40"
      role="dialog"
      aria-modal="true"
      aria-labelledby="update-preference-title"
    >
      <p class="font-mono text-[10px] uppercase tracking-[0.18em] text-gold-light">
        Stay up to date
      </p>
      <h2 id="update-preference-title" class="mt-2 font-display text-2xl font-medium">
        Check for BibleStage updates?
      </h2>
      <p class="mt-3 text-sm leading-6 text-subtle">
        BibleStage can check for updates when it opens and periodically while it is running.
        You will be notified first; the signed update downloads in the background only after
        you choose to install. There is no separate installer file to open.
      </p>
      <p class="mt-3 text-xs leading-5 text-muted">
        Change this preference any time in About. Update packages are verified before installation.
      </p>
      <p v-if="preferenceError" class="mt-3 text-xs leading-5 text-danger" role="alert">
        {{ preferenceError }}
      </p>
      <div class="mt-6 flex flex-col-reverse gap-2 sm:flex-row sm:justify-end">
        <button
          class="rounded-lg border border-white/15 px-4 py-2.5 text-sm font-medium text-subtle transition hover:border-white/30 hover:text-text focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-gold-light"
          type="button"
          @click="setAutomaticUpdateChecks(false)"
        >
          Not now
        </button>
        <button
          class="rounded-lg bg-gold px-4 py-2.5 text-sm font-semibold text-ink transition hover:bg-gold-light focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-gold-light"
          type="button"
          @click="setAutomaticUpdateChecks(true)"
        >
          Enable update checks
        </button>
      </div>
    </section>
  </div>

  <aside
    v-else-if="noticeVisible"
    class="fixed right-4 top-4 z-[60] w-[min(22rem,calc(100vw-2rem))] rounded-xl border border-gold/30 bg-surface p-3 shadow-2xl shadow-black/40"
    role="status"
    aria-live="polite"
  >
    <div class="flex items-start justify-between gap-3">
      <div class="min-w-0">
        <p class="font-mono text-[10px] uppercase tracking-[0.16em] text-gold-light">
          {{ status === "error" ? "Update issue" : "BibleStage update" }}
        </p>
        <h2 class="mt-1 font-display text-lg font-medium">
          <template v-if="status === 'available'">Version {{ update?.version }} is available</template>
          <template v-else-if="status === 'downloading'">Updating BibleStage</template>
          <template v-else-if="status === 'installing'">Applying update</template>
          <template v-else-if="status === 'ready-to-restart'">Update is ready</template>
          <template v-else>Could not complete the update</template>
        </h2>
      </div>
      <button
        class="grid size-7 shrink-0 place-items-center rounded-md text-subtle transition hover:bg-white/5 hover:text-text focus-visible:outline-2 focus-visible:outline-gold-light"
        type="button"
        aria-label="Dismiss update notice"
        @click="dismissUpdateNotice"
      >
        ×
      </button>
    </div>

    <p
      v-if="status === 'available' && update?.body"
      class="mt-2 max-h-16 overflow-y-auto whitespace-pre-line text-xs leading-5 text-subtle"
    >
      {{ update.body }}
    </p>
    <p v-if="status === 'error' && errorMessage" class="mt-2 break-words text-xs leading-5 text-danger" role="alert">
      {{ errorMessage }}
    </p>
    <p v-if="status === 'ready-to-restart'" class="mt-2 text-xs leading-5 text-subtle">
      Restart BibleStage to finish applying the update.
    </p>

    <div v-if="status === 'downloading' || status === 'installing'" class="mt-3">
      <div
        class="h-1.5 overflow-hidden rounded-full bg-ink"
        role="progressbar"
        :aria-valuenow="downloadProgress ?? undefined"
        aria-valuemin="0"
        aria-valuemax="100"
        :aria-label="downloadProgress === null ? 'Downloading update' : `Downloading update: ${downloadProgress}%`"
      >
        <div
          class="h-full rounded-full bg-gold transition-[width] duration-200"
          :class="downloadProgress === null ? 'w-1/3 animate-pulse' : ''"
          :style="downloadProgress === null ? undefined : { width: `${downloadProgress}%` }"
        />
      </div>
      <p class="mt-1 text-right text-[11px] text-muted">
        {{ status === "installing" ? "Applying update…" : downloadProgress === null ? "Downloading in the background…" : `${downloadProgress}%` }}
      </p>
    </div>

    <div v-if="status === 'available' || status === 'error' || status === 'ready-to-restart'" class="mt-3 flex justify-end">
      <button
        class="rounded-md bg-gold px-3 py-2 text-xs font-semibold text-ink transition hover:bg-gold-light focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-gold-light"
        type="button"
        @click="handleNoticeAction"
      >
        {{ status === "ready-to-restart" ? "Restart now" : status === "error" ? (update ? "Retry update" : "Try again") : "Install update" }}
      </button>
    </div>
  </aside>
</template>
