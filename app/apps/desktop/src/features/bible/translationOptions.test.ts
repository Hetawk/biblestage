import { describe, expect, it } from "vitest";
import type { Translation } from "../../types/bible";
import { mergeTranslations, translationAbbreviation } from "./translationOptions";

describe("mergeTranslations", () => {
  it("orders installed translations when the online catalogue is unavailable", () => {
    const installed: Translation[] = [
      { id: "local:web", local_abbreviation: "WEB", local_title: "World English Bible" },
      { id: "local:kjv", local_abbreviation: "KJV", local_title: "King James Version" },
    ];

    expect(mergeTranslations([], installed).map((translation) => translation.id)).toEqual([
      "local:kjv",
      "local:web",
    ]);
  });

  it("uses installed copies and preserves the preferred translation order", () => {
    const online: Translation[] = [
      { id: "online:niv", abbreviation: "NIV", title: "New International Version" },
      { id: "bibleapi:kjv", abbreviation: "KJV", title: "King James Version" },
      { id: "online:esv", abbreviation: "ESV", title: "English Standard Version" },
    ];
    const installed: Translation[] = [
      { id: "local:web", local_abbreviation: "WEB", local_title: "World English Bible" },
      { id: "local:kjv", local_abbreviation: "KJV", local_title: "King James Version" },
    ];

    expect(mergeTranslations(online, installed).map((translation) => translation.id)).toEqual([
      "local:kjv",
      "online:esv",
      "online:niv",
      "local:web",
    ]);
  });

  it("recognizes the NIV 2011 provider abbreviation as NIV", () => {
    const niv: Translation = {
      id: 111,
      abbreviation: "NIV11",
      title: "New International Version 2011",
    };

    expect(translationAbbreviation(niv)).toBe("NIV");
    expect(mergeTranslations([niv], []).map((translation) => translation.id)).toEqual([111]);
  });
});
