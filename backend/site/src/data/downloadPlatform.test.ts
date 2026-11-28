import { describe, expect, it } from "vitest";
import { detectDownloadPlatform } from "./downloadPlatform";

describe("detectDownloadPlatform", () => {
  it("recommends Windows for Windows browsers", () => {
    expect(detectDownloadPlatform("Mozilla/5.0 (Windows NT 10.0; Win64; x64)")).toBe("Windows");
  });

  it("recommends macOS for Mac browsers", () => {
    expect(detectDownloadPlatform("Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7)")).toBe("macOS");
  });

  it("does not recommend a desktop installer for unrecognized platforms", () => {
    expect(detectDownloadPlatform("Mozilla/5.0 (X11; Linux x86_64)")).toBeNull();
  });
});
