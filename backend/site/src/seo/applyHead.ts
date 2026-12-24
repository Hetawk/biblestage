import { headTags } from "./head.ts";
import { documentTitle, type PageSeo } from "./pages.ts";

const managed =
  'meta[name="description"], meta[name="robots"], meta[property^="og:"], meta[name^="twitter:"], link[rel="canonical"]';

/** Keeps the head in step with client-side navigation. */
export function applyHead(page: PageSeo | null, title: string, description: string): void {
  document.title = documentTitle(title);
  document.head.querySelectorAll(managed).forEach((element) => element.remove());
  for (const { tag, attrs } of headTags(page, title, description)) {
    const element = document.createElement(tag);
    for (const [name, value] of Object.entries(attrs)) element.setAttribute(name, value);
    document.head.append(element);
  }
}
