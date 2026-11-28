// Runtime validation coverage for Bible API requests.
import { afterEach, describe, expect, it, vi } from "vitest";
import {
  fetchBibleIndex,
  fetchPassage,
  listChapterVerses,
  listTranslations,
  validateVerseNumbers,
} from "./bible";
import { getJson } from "./http";

afterEach(() => {
  vi.unstubAllGlobals();
});

describe("Bible API client", () => {
  it("loads the default-language translation list from the API response envelope", async () => {
    const fetchMock = vi.fn().mockResolvedValue(
      new Response(JSON.stringify({ data: [{ id: 3034, abbreviation: "BSB" }] }), {
        status: 200,
        headers: { "Content-Type": "application/json" },
      }),
    );
    vi.stubGlobal("fetch", fetchMock);

    await expect(listTranslations()).resolves.toEqual([{ id: 3034, abbreviation: "BSB" }]);

    const requestUrl = new URL(String(fetchMock.mock.calls[0]?.[0]));
    expect(requestUrl.pathname).toBe("/api/v1/bible/translations");
    expect(requestUrl.searchParams.get("language")).toBe("en");
  });

  it("requests translations using the selected language", async () => {
    const fetchMock = vi.fn().mockResolvedValue(
      new Response(JSON.stringify([{ id: 21, abbreviation: "BDS", language_tag: "fr" }]), {
        status: 200,
        headers: { "Content-Type": "application/json" },
      }),
    );
    vi.stubGlobal("fetch", fetchMock);

    await expect(listTranslations("fr")).resolves.toEqual([
      { id: 21, abbreviation: "BDS", language_tag: "fr" },
    ]);

    const requestUrl = new URL(String(fetchMock.mock.calls[0]?.[0]));
    expect(requestUrl.searchParams.get("language")).toBe("fr");
  });

  it("loads a passage using the selected translation and encoded reference", async () => {
    const passage = { reference: "John 3:16", content: "Passage content" };
    const fetchMock = vi.fn().mockResolvedValue(
      new Response(JSON.stringify(passage), {
        status: 200,
        headers: { "Content-Type": "application/json" },
      }),
    );
    vi.stubGlobal("fetch", fetchMock);

    await expect(fetchPassage("JHN.3.16-18", "3034")).resolves.toEqual(passage);

    const requestUrl = new URL(String(fetchMock.mock.calls[0]?.[0]));
    expect(requestUrl.pathname).toBe("/api/v1/bible/passages/JHN.3.16-18");
    expect(requestUrl.searchParams.get("translationId")).toBe("3034");
  });

  it("loads the selected translation's provider index", async () => {
    const index = { books: [{ id: "PSA", title: "Psalms", chapters: [{ id: "1" }] }] };
    const fetchMock = vi.fn().mockResolvedValue(
      new Response(JSON.stringify(index), {
        status: 200,
        headers: { "Content-Type": "application/json" },
      }),
    );
    vi.stubGlobal("fetch", fetchMock);

    await expect(fetchBibleIndex("3034")).resolves.toEqual(index);

    const requestUrl = new URL(String(fetchMock.mock.calls[0]?.[0]));
    expect(requestUrl.pathname).toBe("/api/v1/bible/index");
    expect(requestUrl.searchParams.get("translationId")).toBe("3034");
  });

  it("falls back to the public-domain KJV chapter index when the API route is missing", async () => {
    const fetchMock = vi
      .fn()
      .mockResolvedValueOnce(new Response("not found", { status: 404 }))
      .mockResolvedValueOnce(
        new Response(JSON.stringify({ verses: [{ verse: 1 }, { verse: 2 }, { verse: 3 }] }), {
          status: 200,
          headers: { "Content-Type": "application/json" },
        }),
      );
    vi.stubGlobal("fetch", fetchMock);

    await expect(listChapterVerses("JHN", 3, "bibleapi:kjv")).resolves.toEqual([1, 2, 3]);
    expect(new URL(String(fetchMock.mock.calls[1]?.[0])).href).toBe(
      "https://bible-api.com/data/kjv/JHN/3",
    );
  });

  it("does not use the KJV fallback for other translations", async () => {
    const fetchMock = vi.fn().mockResolvedValue(
      new Response("not found", { status: 404 }),
    );
    vi.stubGlobal("fetch", fetchMock);

    await expect(listChapterVerses("JHN", 3, "3034")).rejects.toThrow("Request failed (404)");
    expect(fetchMock).toHaveBeenCalledTimes(1);
  });

  it("validates provider verse indexes without assuming chapter verse totals", () => {
    expect(validateVerseNumbers([1, 2, 4, 5])).toEqual([1, 2, 4, 5]);
    for (const verses of [[], [0], [1, 1], [1, 3, 2], ["1", 2], null]) {
      expect(() => validateVerseNumbers(verses)).toThrow(
        "The Bible provider returned an invalid chapter index.",
      );
    }
  });
});

describe("API base fallback", () => {
  it("falls back to the production API after a local network failure", async () => {
    const fetchMock = vi
      .fn()
      .mockRejectedValueOnce(new TypeError("Failed to fetch"))
      .mockResolvedValueOnce(
        new Response(JSON.stringify({ status: "ok" }), {
          status: 200,
          headers: { "Content-Type": "application/json" },
        }),
      );
    vi.stubGlobal("fetch", fetchMock);

    await expect(getJson<{ status: string }>("/health")).resolves.toEqual({ status: "ok" });

    expect(fetchMock.mock.calls[1]?.[0]).toBe(
      "https://biblestage.ekddigital.com/api/v1/health",
    );
  });
});
