import { describe, expect, it } from "vitest";
import { detectDownloadArchitecture, detectDownloadPlatform } from "./downloadPlatform";

describe("detectDownloadPlatform", () => {
  it("recommends Windows for Windows browsers", () => {
    expect(detectDownloadPlatform("Mozilla/5.0 (Windows NT 10.0; Win64; x64)")).toBe("Windows");
  });

  describe("detectDownloadArchitecture", () => {
    it("maps supported browser architecture hints to installer architectures", async () => {
      await expect(
        detectDownloadArchitecture({
          getHighEntropyValues: async () => ({ architecture: "arm" }),
        }),
      ).resolves.toBe("arm64");
      await expect(
        detectDownloadArchitecture({
          getHighEntropyValues: async () => ({ architecture: "x86" }),
        }),
      ).resolves.toBe("x64");
    });

    it("leaves processor selection manual when hints are unavailable", async () => {
      await expect(detectDownloadArchitecture()).resolves.toBeNull();
      await expect(
        detectDownloadArchitecture({
          getHighEntropyValues: async () => {
            throw new Error("Hints are unavailable");
          },
        }),
      ).resolves.toBeNull();
    });
  });

  it("recommends macOS for Mac browsers", () => {
    expect(detectDownloadPlatform("Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7)")).toBe("macOS");
  });

  it("recommends Linux for Linux desktop browsers", () => {
    expect(detectDownloadPlatform("Mozilla/5.0 (X11; Linux x86_64)")).toBe("Linux");
  });

  it("does not recommend a desktop installer for mobile browsers", () => {
    expect(detectDownloadPlatform("Mozilla/5.0 (Linux; Android 14)")).toBeNull();
    expect(detectDownloadPlatform("Mozilla/5.0 (iPhone; CPU iPhone OS 17_0 like Mac OS X)")).toBeNull();
  });
});
