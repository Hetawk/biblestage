import { headTags, softwareJsonLd, type HeadTag } from "./head.ts";
import { canonicalUrl, documentTitle, notFoundPage, pages, type PageSeo } from "./pages.ts";

export const headMarker = "<!--page-head-->";

const escapeHtml = (value: string): string =>
  value.replaceAll("&", "&amp;").replaceAll('"', "&quot;").replaceAll("<", "&lt;").replaceAll(">", "&gt;");

function renderTag({ tag, attrs }: HeadTag): string {
  const attributes = Object.entries(attrs)
    .map(([name, value]) => `${name}="${escapeHtml(value)}"`)
    .join(" ");
  return `<${tag} ${attributes} />`;
}

/** Fills the template's marker with the title and tags for one page. */
export function renderHtml(template: string, page: PageSeo | null, extra: string[] = []): string {
  const { title, description } = page ?? notFoundPage;
  const lines = [
    `<title>${escapeHtml(documentTitle(title))}</title>`,
    ...headTags(page, title, description).map(renderTag),
    ...extra,
  ];
  if (page && (page.path === pages.home.path || page.path === pages.downloads.path)) {
    const json = JSON.stringify(softwareJsonLd(pages.home.description)).replaceAll("<", "\\u003c");
    lines.push(`<script type="application/ld+json">${json}</script>`);
  }
  return template.replace(headMarker, () => lines.join("\n    "));
}

export function renderSitemap(): string {
  const urls = Object.values(pages)
    .map((page) => `  <url><loc>${canonicalUrl(page.path)}</loc></url>`)
    .join("\n");
  return `<?xml version="1.0" encoding="UTF-8"?>\n<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">\n${urls}\n</urlset>\n`;
}
