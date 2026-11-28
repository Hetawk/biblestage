import { describe, expect, it } from "vitest";
import { isUnpublishedUpdateManifestError } from "./updateErrors";

describe("update manifest errors", () => {
  it("recognizes an unpublished release manifest", () => {
    expect(
      isUnpublishedUpdateManifestError(
        "Could not fetch a valid release JSON from the remote",
      ),
    ).toBe(true);
  });

  it("does not suppress other updater failures", () => {
    expect(isUnpublishedUpdateManifestError("Connection timed out")).toBe(false);
    expect(isUnpublishedUpdateManifestError("Invalid update signature")).toBe(false);
  });
});
