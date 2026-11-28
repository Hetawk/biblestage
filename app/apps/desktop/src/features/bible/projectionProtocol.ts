export const PROJECTION_CHANNEL = "biblestage-projection";
export const PROJECTION_STATE_EVENT = "projection:state";
export const PROJECTION_REQUEST_EVENT = "projection:request";

export interface ProjectionState {
  reference: string;
  content: string;
  secondaryContent: string;
  fontSize: number;
  backgroundId: string;
}

export type ProjectionMessage =
  | { type: "state"; state: ProjectionState }
  | { type: "request" };

export function isProjectionState(value: unknown): value is ProjectionState {
  if (!value || typeof value !== "object") return false;
  const state = value as Record<string, unknown>;
  return typeof state.reference === "string"
    && typeof state.content === "string"
    && typeof state.secondaryContent === "string"
    && typeof state.fontSize === "number"
    && Number.isFinite(state.fontSize)
    && typeof state.backgroundId === "string";
}

export function isProjectionMessage(value: unknown): value is ProjectionMessage {
  if (!value || typeof value !== "object") return false;
  const message = value as Record<string, unknown>;
  if (message.type === "state") return isProjectionState(message.state);
  return message.type === "request";
}
