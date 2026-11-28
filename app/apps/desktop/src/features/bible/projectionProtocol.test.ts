import { describe, expect, it } from "vitest";
import { isProjectionMessage, isProjectionState } from "./projectionProtocol";

describe("projection protocol", () => {
  it("accepts projection state and refresh requests", () => {
    const state = {
      reference: "John 3:16",
      content: "<p>For God so loved the world.</p>",
      secondaryContent: "",
      fontSize: 24,
      backgroundId: "mountain-dawn",
    };

    expect(isProjectionState(state)).toBe(true);
    expect(isProjectionMessage({ type: "state", state })).toBe(true);
    expect(isProjectionMessage({ type: "request" })).toBe(true);
  });

  it("rejects malformed or unknown messages", () => {
    expect(isProjectionState({ content: "", fontSize: Number.NaN })).toBe(false);
    expect(isProjectionState({
      reference: 16,
      content: "<p>For God so loved the world.</p>",
      secondaryContent: "",
      fontSize: 24,
      backgroundId: "mountain-dawn",
    })).toBe(false);
    expect(isProjectionMessage({ type: "navigate", direction: "forward" })).toBe(false);
    expect(isProjectionMessage({ type: "execute", content: "..." })).toBe(false);
  });
});
