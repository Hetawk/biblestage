import { emitTo, listen } from "@tauri-apps/api/event";
import { isTauri } from "@tauri-apps/api/core";
import { WebviewWindow } from "@tauri-apps/api/webviewWindow";
import { computed, onBeforeUnmount, onMounted, ref, watch, type Ref } from "vue";
import type { Passage } from "../../types/bible";
import {
  isProjectionMessage,
  PROJECTION_CHANNEL,
  PROJECTION_REQUEST_EVENT,
  PROJECTION_STATE_EVENT,
  type ProjectionState,
} from "./projectionProtocol";

interface ProjectionOptions {
  passage: Ref<Passage | null>;
  secondaryPassage: Ref<Passage | null>;
  reference: Ref<string>;
  fontSize: Ref<number>;
  backgroundId: Ref<string>;
}

export function useProjection(options: ProjectionOptions) {
  const projecting = ref(false);
  const projectionFullscreen = ref(false);
  const supportsProjectionFullscreen = isTauri();
  const errorMessage = ref("");
  const state = computed<ProjectionState>(() => ({
    reference: options.passage.value?.reference?.trim() || options.reference.value.trim(),
    content: options.passage.value?.content ?? "",
    secondaryContent: options.secondaryPassage.value?.content ?? "",
    fontSize: options.fontSize.value,
    backgroundId: options.backgroundId.value,
  }));
  let browserChannel: BroadcastChannel | null = null;
  let browserWindow: Window | null = null;
  let nativeWindow: WebviewWindow | null = null;
  let closeMonitor: number | undefined;
  let unlistenRequest: (() => void) | undefined;
  let bridgeReady: Promise<void> = Promise.resolve();

  function reportError(error: unknown, fallback: string): void {
    errorMessage.value = error instanceof Error ? error.message : fallback;
  }

  async function sendState(): Promise<void> {
    if (isTauri()) {
      await emitTo("projection", PROJECTION_STATE_EVENT, state.value);
    } else {
      browserChannel?.postMessage({ type: "state", state: state.value });
    }
  }

  function handleBrowserMessage(event: MessageEvent<unknown>): void {
    if (!isProjectionMessage(event.data)) return;
    if (event.data.type === "request" && projecting.value) {
      void sendState().catch((error: unknown) =>
        reportError(error, "Could not update the projection window."),
      );
    }
  }

  async function initializeNativeBridge(): Promise<void> {
    unlistenRequest = await listen(PROJECTION_REQUEST_EVENT, () => {
      if (projecting.value) {
        void sendState().catch((error: unknown) =>
          reportError(error, "Could not update the projection window."),
        );
      }
    });
  }

  function monitorBrowserWindow(): void {
    if (closeMonitor !== undefined) window.clearInterval(closeMonitor);
    closeMonitor = window.setInterval(() => {
      if (browserWindow?.closed) {
        browserWindow = null;
        projecting.value = false;
        if (closeMonitor !== undefined) window.clearInterval(closeMonitor);
        closeMonitor = undefined;
      }
    }, 500);
  }

  async function openNativeWindow(): Promise<void> {
    if (nativeWindow) {
      await nativeWindow.setFocus();
      return;
    }

    const projectionUrl = new URL(window.location.href);
    projectionUrl.searchParams.set("window", "projection");
    const target = new WebviewWindow("projection", {
      url: `${projectionUrl.pathname}${projectionUrl.search}${projectionUrl.hash}`,
      title: "BibleStage Projection",
      width: 1280,
      height: 720,
      minWidth: 640,
      minHeight: 360,
      center: true,
    });
    nativeWindow = target;

    await new Promise<void>((resolve, reject) => {
      void target.once("tauri://created", () => resolve()).catch(reject);
      void target.once<{ message?: string }>("tauri://error", (event) => {
        reject(new Error(event.payload.message ?? "Could not create the projection window."));
      }).catch(reject);
    }).catch((error: unknown) => {
      nativeWindow = null;
      throw error;
    });

    void target.once("tauri://destroyed", () => {
      if (nativeWindow === target) {
        nativeWindow = null;
        projecting.value = false;
        projectionFullscreen.value = false;
      }
    }).catch((error: unknown) => {
      reportError(error, "Could not monitor the projection window.");
    });
    await target.setFocus();
    projectionFullscreen.value = await target.isFullscreen();
  }

  async function startProjection(): Promise<void> {
    if (!state.value.content.trim()) {
      errorMessage.value = "Open a passage before starting projection.";
      return;
    }

    errorMessage.value = "";
    try {
      if (isTauri()) {
        await bridgeReady;
        await openNativeWindow();
      } else {
        if (!browserWindow || browserWindow.closed) {
          const projectionUrl = new URL(window.location.href);
          projectionUrl.searchParams.set("window", "projection");
          browserWindow = window.open(
            projectionUrl.toString(),
            "biblestage-projection",
            "popup=yes,width=1280,height=720",
          );
          if (!browserWindow) {
            throw new Error("The browser blocked the projection window. Allow pop-ups and try again.");
          }
          monitorBrowserWindow();
        } else {
          browserWindow.focus();
        }
      }
      projecting.value = true;
      await sendState();
    } catch (error) {
      reportError(error, "Could not start the projection window.");
      projecting.value = false;
    }
  }

  async function stopProjection(): Promise<void> {
    errorMessage.value = "";
    try {
      if (isTauri() && nativeWindow) {
        await nativeWindow.close();
        nativeWindow = null;
      } else if (browserWindow && !browserWindow.closed) {
        browserWindow.close();
        browserWindow = null;
      }
      projecting.value = false;
      projectionFullscreen.value = false;
      if (closeMonitor !== undefined) window.clearInterval(closeMonitor);
      closeMonitor = undefined;
    } catch (error) {
      reportError(error, "Could not close the projection window.");
    }
  }

  async function toggleProjectionFullscreen(): Promise<void> {
    if (!nativeWindow) {
      errorMessage.value = "Full-screen controls are available for the desktop projection window.";
      return;
    }

    errorMessage.value = "";
    try {
      const nextState = !(await nativeWindow.isFullscreen());
      await nativeWindow.setFullscreen(nextState);
      projectionFullscreen.value = nextState;
    } catch (error) {
      reportError(error, "Could not change the projection window size.");
    }
  }

  watch(state, () => {
    if (projecting.value) {
      void sendState().catch((error: unknown) =>
        reportError(error, "Could not update the projection window."),
      );
    }
  });

  onMounted(() => {
    if (isTauri()) {
      bridgeReady = initializeNativeBridge();
      void bridgeReady.catch((error: unknown) => {
        reportError(error, "Could not connect the projection controls.");
      });
    } else {
      browserChannel = new BroadcastChannel(PROJECTION_CHANNEL);
      browserChannel.addEventListener("message", handleBrowserMessage);
    }
  });

  onBeforeUnmount(() => {
    unlistenRequest?.();
    browserChannel?.removeEventListener("message", handleBrowserMessage);
    browserChannel?.close();
    if (closeMonitor !== undefined) window.clearInterval(closeMonitor);
  });

  return {
    errorMessage,
    projecting,
    projectionFullscreen,
    startProjection,
    stopProjection,
    supportsProjectionFullscreen,
    toggleProjectionFullscreen,
  };
}
