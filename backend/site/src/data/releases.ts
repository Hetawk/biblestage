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

export interface PublicReleaseCatalog {
  artifacts: PublicArtifact[];
  issues: string[];
}

export const releases: ProductRelease[] = [];

export function getPublicReleaseCatalog(items: ProductRelease[]): PublicReleaseCatalog {
  const artifacts: PublicArtifact[] = [];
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

    artifacts.push(...releaseArtifacts);
  }

  return { artifacts, issues };
}
