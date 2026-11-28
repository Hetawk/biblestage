import { describe, expect, it } from "vitest";
import { backgroundPresets } from "./backgroundPresets";

describe("background asset registry", () => {
  it("uses unique IDs for selectable backgrounds", () => {
    const ids = backgroundPresets.map((background) => background.id);
    expect(new Set(ids).size).toBe(ids.length);
  });

  it.each(backgroundPresets.filter((background) => background.imageSrc))(
    "references $id from a local path",
    (background) => expect(background.imageSrc).toMatch(/^\/backgrounds\//),
  );

  it.each(backgroundPresets.filter((background) => background.category === "photography"))(
    "retains attribution and licence details for $id",
    (background) => {
      expect(background.credit).toBeDefined();
      if (!background.credit) throw new Error(`Background ${background.id} has no photo credit`);

      expect(background.credit.sourceUrl).toBe(
        `https://unsplash.com/photos/${background.credit.sourceId}`,
      );
      expect(background.credit.licenseUrl).toBe("https://unsplash.com/license");
      expect(background.credit.sourceFilename).toMatch(/^[a-z0-9-]+\.jpg$/);
      expect(background.imageSrc).toBe(
        `/backgrounds/photos/${background.credit.sourceFilename.replace(/\.jpg$/, ".webp")}`,
      );
    },
  );
});
