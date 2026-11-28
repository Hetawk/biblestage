import { isTauri } from "@tauri-apps/api/core";
import { relaunch } from "@tauri-apps/plugin-process";
import { check, type Update } from "@tauri-apps/plugin-updater";
import { computed, ref, shallowRef } from "vue";
import { isUnpublishedUpdateManifestError } from "./updateErrors";
import { readAutoUpdateChecks, writeAutoUpdateChecks } from "./updatePreferences";

export type UpdateStatus =
  | "idle"
  | "checking"
  | "up-to-date"
  | "unavailable"
  | "available"
  | "downloading"
  | "installing"
  | "ready-to-restart"
  | "error";

const automaticCheckIntervalMs = 6 * 60 * 60 * 1000;
const automaticChecksEnabled = ref<boolean | null>(null);
const status = ref<UpdateStatus>("idle");
const update = shallowRef<Update | null>(null);
const errorMessage = ref<string | null>(null);
const preferenceError = ref<string | null>(null);
const noticeDismissed = ref(false);
const downloadProgress = ref<number | null>(null);
const needsInitialChoice = computed(
  () => isTauri() && automaticChecksEnabled.value === null,
);
const noticeVisible = computed(
  () =>
    !noticeDismissed.value &&
    ["available", "downloading", "installing", "ready-to-restart", "error"].includes(
      status.value,
    ),
);

let initialized = false;
let automaticCheckTimer: number | undefined;

function formatError(error: unknown): string {
  return error instanceof Error ? error.message : String(error);
}

function startAutomaticChecks(): void {
  stopAutomaticChecks();
  void checkForUpdates();
  automaticCheckTimer = window.setInterval(() => {
    void checkForUpdates();
  }, automaticCheckIntervalMs);
}

function stopAutomaticChecks(): void {
  if (automaticCheckTimer !== undefined) {
    window.clearInterval(automaticCheckTimer);
    automaticCheckTimer = undefined;
  }
}

export function initializeAppUpdater(): void {
  if (!isTauri() || initialized) return;
  initialized = true;

  try {
    automaticChecksEnabled.value = readAutoUpdateChecks(window.localStorage);
  } catch (error) {
    preferenceError.value = `Could not read the update preference: ${formatError(error)}`;
    return;
  }

  if (automaticChecksEnabled.value) startAutomaticChecks();
}

export function disposeAppUpdater(): void {
  stopAutomaticChecks();
}

export function setAutomaticUpdateChecks(enabled: boolean): void {
  if (!isTauri()) return;

  try {
    writeAutoUpdateChecks(window.localStorage, enabled);
    automaticChecksEnabled.value = enabled;
    preferenceError.value = null;
  } catch (error) {
    preferenceError.value = `Could not save the update preference: ${formatError(error)}`;
    return;
  }

  if (enabled) {
    startAutomaticChecks();
  } else {
    stopAutomaticChecks();
  }
}

export async function checkForUpdates(): Promise<void> {
  if (!isTauri() || ["checking", "downloading", "installing", "ready-to-restart"].includes(status.value)) {
    return;
  }

  noticeDismissed.value = false;
  errorMessage.value = null;
  status.value = "checking";

  try {
    if (update.value) {
      await update.value.close();
      update.value = null;
    }

    update.value = await check();
    status.value = update.value ? "available" : "up-to-date";
  } catch (error) {
    if (isUnpublishedUpdateManifestError(formatError(error))) {
      status.value = "unavailable";
      return;
    }

    console.error("BibleStage update check failed", error);
    errorMessage.value = formatError(error);
    status.value = "error";
  }
}

export async function downloadAndInstallUpdate(): Promise<void> {
  if (!update.value || !isTauri()) return;

  const selectedUpdate = update.value;
  let downloadedBytes = 0;
  let contentLength: number | undefined;

  errorMessage.value = null;
  downloadProgress.value = null;
  status.value = "downloading";

  try {
    await selectedUpdate.downloadAndInstall((event) => {
      if (event.event === "Started") {
        contentLength = event.data.contentLength;
        downloadProgress.value = contentLength ? 0 : null;
      } else if (event.event === "Progress") {
        downloadedBytes += event.data.chunkLength;
        downloadProgress.value = contentLength
          ? Math.min(99, Math.floor((downloadedBytes / contentLength) * 100))
          : null;
      } else if (event.event === "Finished") {
        downloadProgress.value = 100;
        status.value = "installing";
      }
    });
    status.value = "ready-to-restart";
  } catch (error) {
    console.error("BibleStage update installation failed", error);
    errorMessage.value = formatError(error);
    status.value = "error";
  }
}

export async function restartToFinishUpdate(): Promise<void> {
  if (status.value !== "ready-to-restart") return;

  try {
    await relaunch();
  } catch (error) {
    console.error("BibleStage could not restart after updating", error);
    errorMessage.value = formatError(error);
  }
}

export function dismissUpdateNotice(): void {
  noticeDismissed.value = true;
}

export function useAppUpdater() {
  return {
    automaticChecksEnabled,
    downloadProgress,
    errorMessage,
    needsInitialChoice,
    noticeVisible,
    preferenceError,
    status,
    update,
  };
}
