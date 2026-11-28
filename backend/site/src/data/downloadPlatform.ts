export type DownloadPlatform = "macOS" | "Windows";

export function detectDownloadPlatform(userAgent: string): DownloadPlatform | null {
  if (/windows/i.test(userAgent)) return "Windows";
  if (/macintosh|mac os x/i.test(userAgent)) return "macOS";
  return null;
}
