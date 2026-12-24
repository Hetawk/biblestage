import { releases } from "../data/releases.ts";
import { canonicalUrl, documentTitle, shareImage, siteUrl, type PageSeo } from "./pages.ts";

export interface HeadTag {
  tag: "meta" | "link";
  attrs: Record<string, string>;
}

const meta = (key: "name" | "property", value: string, content: string): HeadTag => ({
  tag: "meta",
  attrs: { [key]: value, content },
});

/** Head tags for one public page; `null` means the not-found page. */
export function headTags(page: PageSeo | null, title: string, description: string): HeadTag[] {
  if (!page) {
    return [meta("name", "description", description), meta("name", "robots", "noindex")];
  }

  const url = canonicalUrl(page.path);
  const fullTitle = documentTitle(title);
  return [
    meta("name", "description", description),
    { tag: "link", attrs: { rel: "canonical", href: url } },
    meta("property", "og:type", "website"),
    meta("property", "og:site_name", "BibleStage"),
    meta("property", "og:title", fullTitle),
    meta("property", "og:description", description),
    meta("property", "og:url", url),
    meta("property", "og:image", shareImage),
    meta("property", "og:image:width", "1200"),
    meta("property", "og:image:height", "630"),
    meta("property", "og:image:alt", "BibleStage desktop app showing the Bible reader"),
    meta("name", "twitter:card", "summary_large_image"),
    meta("name", "twitter:title", fullTitle),
    meta("name", "twitter:description", description),
    meta("name", "twitter:image", shareImage),
  ];
}

export function softwareJsonLd(description: string): Record<string, unknown> {
  const latest = releases.find((release) => release.status === "published");
  return {
    "@context": "https://schema.org",
    "@type": "SoftwareApplication",
    name: "BibleStage",
    description,
    url: canonicalUrl("/"),
    image: shareImage,
    operatingSystem: "macOS, Windows, Linux",
    applicationCategory: "DesktopApplication",
    softwareVersion: latest?.version,
    downloadUrl: `${siteUrl}/downloads`,
    license: "https://github.com/Hetawk/biblestage/blob/main/LICENSE",
    offers: { "@type": "Offer", price: "0", priceCurrency: "USD" },
    publisher: { "@type": "Organization", name: "EKD Digital", url: "https://ekddigital.com" },
  };
}
