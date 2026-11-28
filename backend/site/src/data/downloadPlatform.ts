export type DownloadPlatform = "macOS" | "Windows" | "Linux";
export type DownloadArchitecture = "arm64" | "x64";

export interface UserAgentArchitectureHints {
  getHighEntropyValues(
    hints: string[],
  ): Promise<{ architecture?: string }>;
}

export function detectDownloadPlatform(userAgent: string): DownloadPlatform | null {
  if (/android|iphone|ipad|ipod/i.test(userAgent)) return null;
  if (/windows/i.test(userAgent)) return "Windows";
  if (/macintosh|mac os x/i.test(userAgent)) return "macOS";
  if (/linux/i.test(userAgent)) return "Linux";
  return null;
}

export async function detectDownloadArchitecture(
  userAgentData?: UserAgentArchitectureHints,
): Promise<DownloadArchitecture | null> {
  if (!userAgentData) return null;

  try {
    const { architecture } = await userAgentData.getHighEntropyValues(["architecture"]);
    if (architecture && /^(arm|arm64|aarch64)$/i.test(architecture)) return "arm64";
    if (architecture && /^(x86|x86_64|x64)$/i.test(architecture)) return "x64";
  } catch {
    return null;
  }

  return null;
}
