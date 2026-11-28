import { describe, expect, it } from "vitest";
import { readAutoUpdateChecks, writeAutoUpdateChecks } from "./updatePreferences";

function createStorage(): Pick<Storage, "getItem" | "setItem"> {
  const values = new Map<string, string>();
  return {
    getItem: (key) => values.get(key) ?? null,
    setItem: (key, value) => values.set(key, value),
  };
}

describe("automatic update check preference", () => {
  it("asks on first launch when no preference has been saved", () => {
    expect(readAutoUpdateChecks(createStorage())).toBeNull();
  });

  it("persists both enabled and disabled choices", () => {
    const storage = createStorage();

    writeAutoUpdateChecks(storage, true);
    expect(readAutoUpdateChecks(storage)).toBe(true);

    writeAutoUpdateChecks(storage, false);
    expect(readAutoUpdateChecks(storage)).toBe(false);
  });
});
