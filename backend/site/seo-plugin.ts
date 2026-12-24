import type { Plugin } from "vite";
import { notFoundPage, pages, type PageSeo } from "./src/seo/pages.ts";
import { headMarker, renderHtml, renderSitemap } from "./src/seo/renderHtml.ts";

/**
 * Writes one HTML file per public page (the Go handler serves `/docs` from
 * `docs.html`), a noindex `404.html` and the sitemap.
 */
export function seoPlugin(): Plugin {
  return {
    name: "biblestage-seo",
    transformIndexHtml(html, context) {
      // Dev server only; the build fills the marker per page below.
      return context.server ? renderHtml(html, pages.home) : html;
    },
    generateBundle: {
      order: "post",
      handler(_options, bundle) {
        const index = bundle["index.html"];
        if (index?.type !== "asset") return;
        const template = String(index.source);
        if (!template.includes(headMarker)) this.error(`index.html is missing ${headMarker}`);

        const chunks = Object.values(bundle).filter((output) => output.type === "chunk");
        // Fetch the page's chunk with the entry script instead of after it.
        const preloads = (component: string): string[] => {
          const chunk = chunks.find((output) => output.facadeModuleId?.endsWith(`/pages/${component}.vue`));
          if (!chunk) return [];
          const entry = chunks.find((output) => output.isEntry)?.fileName;
          return [chunk.fileName, ...chunk.imports]
            .filter((file) => file !== entry)
            .map((file) => `<link rel="modulepreload" crossorigin href="/${file}" />`);
        };
        const emit = (fileName: string, source: string) => this.emitFile({ type: "asset", fileName, source });

        for (const page of Object.values(pages) as PageSeo[]) {
          const html = renderHtml(template, page, preloads(page.component));
          if (page.path === "/") index.source = html;
          else emit(`${page.path.slice(1)}.html`, html);
        }
        emit("404.html", renderHtml(template, null, preloads(notFoundPage.component)));
        emit("sitemap.xml", renderSitemap());
      },
    },
  };
}
