import { describe, expect, it } from "vitest";
import { getPublicReleaseCatalog, releases, type ProductRelease } from "./releases";

const readyRelease: ProductRelease = {
  version: "1.0.0",
  releasedAt: "2026-11-28",
  status: "published",
  artifacts: [
    {
      platform: "Windows",
      architecture: "x64",
      fileName: "BibleStage-1.0.0-windows-x64.exe",
      url: "https://downloads.example.com/BibleStage-1.0.0-windows-x64.exe",
      sha256: "a".repeat(64),
      sizeBytes: 1024,
    },
  ],
};

describe("public release catalogue", () => {
  it("publishes the verified desktop installers", () => {
    const catalog = getPublicReleaseCatalog(releases);

    expect(catalog.issues).toEqual([]);
    expect(catalog.releases.map((release) => release.version)).toEqual(["0.1.2", "0.1.0"]);
    expect(catalog.artifacts.map((artifact) => artifact.fileName).sort()).toEqual([
      "BibleStage_0.1.2_aarch64.AppImage",
      "BibleStage_0.1.2_aarch64.dmg",
      "BibleStage_0.1.2_x64-setup.exe",
      "BibleStage_0.1.2_x64.AppImage",
      "BibleStage_0.1.2_x64.dmg",
      "BibleStage_0.1.0_aarch64.dmg",
      "BibleStage_0.1.0_x64-setup.exe",
      "BibleStage_0.1.0_x64.dmg",
    ].sort());
    expect(
      catalog.releases[0]?.artifacts
        .filter((artifact) => artifact.platform === "Linux")
        .map((artifact) => artifact.architecture),
    ).toEqual(["x64", "aarch64"]);
  });

  it("keeps draft releases out of public downloads", () => {
    const catalog = getPublicReleaseCatalog([{ ...readyRelease, status: "draft" }]);
    expect(catalog.releases).toEqual([]);
    expect(catalog.artifacts).toEqual([]);
    expect(catalog.issues).toEqual([]);
  });

  it("orders published releases with the newest release first", () => {
    const olderRelease: ProductRelease = {
      ...readyRelease,
      version: "0.9.9",
      releasedAt: "2025-11-28T16:21:56Z",
    };
    const catalog = getPublicReleaseCatalog([olderRelease, readyRelease]);

    expect(catalog.releases.map((release) => release.version)).toEqual(["1.0.0", "0.9.9"]);
    expect(catalog.releases[0]?.artifacts[0]?.version).toBe("1.0.0");
  });

  it("publishes only artifacts with HTTPS links, checksums, and sizes", () => {
    const catalog = getPublicReleaseCatalog([readyRelease]);
    expect(catalog.artifacts).toHaveLength(1);
    expect(catalog.artifacts[0]?.fileName).toBe("BibleStage-1.0.0-windows-x64.exe");
    expect(catalog.issues).toEqual([]);
  });

  it("publishes verified Linux AppImage artifacts", () => {
    const linuxRelease: ProductRelease = {
      ...readyRelease,
      artifacts: [
        {
          ...readyRelease.artifacts[0]!,
          platform: "Linux",
          architecture: "aarch64",
          fileName: "BibleStage_aarch64.AppImage",
          url: "https://downloads.example.com/BibleStage_aarch64.AppImage",
        },
      ],
    };

    const catalog = getPublicReleaseCatalog([linuxRelease]);
    expect(catalog.artifacts[0]?.platform).toBe("Linux");
    expect(catalog.artifacts[0]?.architecture).toBe("aarch64");
    expect(catalog.issues).toEqual([]);
  });

  it("withholds the whole release and reports incomplete artifact metadata", () => {
    const release: ProductRelease = {
      ...readyRelease,
      artifacts: [
        {
          ...readyRelease.artifacts[0]!,
          url: "http://downloads.example.com/BibleStage.exe",
          sha256: "not-verified",
        },
      ],
    };

    const catalog = getPublicReleaseCatalog([release]);
    expect(catalog.artifacts).toEqual([]);
    expect(catalog.issues).toHaveLength(1);
  });
});
