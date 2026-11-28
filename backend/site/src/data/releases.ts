export type Platform = "Windows" | "macOS" | "Linux";

export interface ReleaseArtifact {
  platform: Platform;
  architecture: string;
  fileName: string;
  url: string;
  sha256: string;
  sizeBytes: number;
}

export interface ProductRelease {
  version: string;
  releasedAt: string;
  status: "draft" | "published";
  artifacts: ReleaseArtifact[];
}

export interface PublicArtifact extends ReleaseArtifact {
  version: string;
  releasedAt: string;
}

export interface PublicRelease {
  version: string;
  releasedAt: string;
  artifacts: PublicArtifact[];
}

export interface PublicReleaseCatalog {
  releases: PublicRelease[];
  artifacts: PublicArtifact[];
  issues: string[];
}

export const releases: ProductRelease[] = [
  {
    version: "0.1.0",
    releasedAt: "2026-11-28T16:21:56Z",
    status: "published",
    artifacts: [
      {
        platform: "macOS",
        architecture: "aarch64",
        fileName: "BibleStage_0.1.0_aarch64.dmg",
        url: "https://github.com/Hetawk/biblestage/releases/download/v0.1.0/BibleStage_0.1.0_aarch64.dmg",
        sha256: "0113a3aadf73c035512b4db14b7955ee09ab6f50904794fc9133e7f81fa2578d",
        sizeBytes: 11884971,
      },
      {
        platform: "macOS",
        architecture: "x86_64",
        fileName: "BibleStage_0.1.0_x64.dmg",
        url: "https://github.com/Hetawk/biblestage/releases/download/v0.1.0/BibleStage_0.1.0_x64.dmg",
        sha256: "60e51b9ef193fd22942cc5b4c6603bf8e34122e05d718e0addaa628f28428a4d",
        sizeBytes: 12423294,
      },
      {
        platform: "Windows",
        architecture: "x64",
        fileName: "BibleStage_0.1.0_x64-setup.exe",
        url: "https://github.com/Hetawk/biblestage/releases/download/v0.1.0/BibleStage_0.1.0_x64-setup.exe",
        sha256: "a77b953d3e015324ea0c67de46d6ee6c609eb2949242a0626ed5d88873b2295d",
        sizeBytes: 9428959,
      },
    ],
  },
];

export function getPublicReleaseCatalog(items: ProductRelease[]): PublicReleaseCatalog {
  const publicReleases: PublicRelease[] = [];
  const issues: string[] = [];

  for (const release of items) {
    if (release.status !== "published") {
      continue;
    }

    const releaseArtifacts: PublicArtifact[] = [];
    let releaseIsValid = release.artifacts.length > 0;

    if (!releaseIsValid || Number.isNaN(Date.parse(release.releasedAt))) {
      issues.push(`Release ${release.version} is missing valid release metadata.`);
      continue;
    }

    for (const artifact of release.artifacts) {
      const isSecureUrl = URL.canParse(artifact.url) && new URL(artifact.url).protocol === "https:";
      const hasChecksum = /^[a-f\d]{64}$/i.test(artifact.sha256);
      const hasSize = Number.isSafeInteger(artifact.sizeBytes) && artifact.sizeBytes > 0;

      if (!isSecureUrl || !hasChecksum || !hasSize || !artifact.fileName.trim()) {
        releaseIsValid = false;
        break;
      }

      releaseArtifacts.push({
        ...artifact,
        version: release.version,
        releasedAt: release.releasedAt,
      });
    }

    if (!releaseIsValid) {
      issues.push(`Release ${release.version} has incomplete or unverifiable download details.`);
      continue;
    }

    publicReleases.push({
      version: release.version,
      releasedAt: release.releasedAt,
      artifacts: releaseArtifacts,
    });
  }

  publicReleases.sort(
    (left, right) =>
      Date.parse(right.releasedAt) - Date.parse(left.releasedAt) ||
      right.version.localeCompare(left.version, undefined, { numeric: true }),
  );

  return {
    releases: publicReleases,
    artifacts: publicReleases.flatMap((release) => release.artifacts),
    issues,
  };
}
