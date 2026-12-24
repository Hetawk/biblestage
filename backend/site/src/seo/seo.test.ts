import { describe, expect, it } from "vitest";
import { createMemoryHistory } from "vue-router";
import { createSiteRouter } from "../router";
import { pages } from "./pages";
import { headMarker, renderHtml, renderSitemap } from "./renderHtml";

const template = `<head>${headMarker}</head>`;

describe("public page metadata", () => {
  it.each(Object.values(pages))("gives $path its own head", (page) => {
    const html = renderHtml(template, page);
    expect(page.description.length).toBeLessThan(160);
    expect(html).toContain(`rel="canonical" href="https://biblestage.ekddigital.com${page.path}"`);
    expect(html).toContain('property="og:image"');
    expect(html).toContain('name="twitter:card"');
    expect(createSiteRouter(createMemoryHistory()).resolve(page.path).name).not.toBe("not-found");
    expect(renderSitemap()).toContain(`<loc>https://biblestage.ekddigital.com${page.path}</loc>`);
  });

  it("describes the software as free structured data on the home page", () => {
    const json = renderHtml(template, pages.home).match(/ld\+json">(.*?)<\/script>/s)?.[1] ?? "";
    expect(JSON.parse(json)).toMatchObject({ "@type": "SoftwareApplication", offers: { price: "0" } });
  });

  it("keeps the not-found page out of search results", () => {
    const html = renderHtml(template, null);
    expect(html).toContain('content="noindex"');
    expect(html).not.toContain("canonical");
  });
});
