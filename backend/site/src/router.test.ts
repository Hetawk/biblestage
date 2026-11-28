import { afterEach, describe, expect, it } from "vitest";
import { createMemoryHistory } from "vue-router";
import { createSiteRouter } from "./router";

describe("public website routes", () => {
  const router = createSiteRouter(createMemoryHistory());

  afterEach(async () => {
    await router.replace("/");
  });

  it.each([
    ["/", "home"],
    ["/docs", "docs"],
    ["/downloads", "downloads"],
    ["/terms", "terms"],
    ["/privacy", "privacy"],
    ["/support", "support"],
  ])("resolves %s to the %s page", async (path, name) => {
    await router.push(path);
    expect(router.currentRoute.value.name).toBe(name);
  });

  it("uses a not-found page for unknown paths", async () => {
    await router.push("/not-a-page");
    expect(router.currentRoute.value.name).toBe("not-found");
  });
});
