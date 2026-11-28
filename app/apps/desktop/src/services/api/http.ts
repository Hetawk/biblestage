interface ApiErrorBody {
  error?: {
    message?: unknown;
  };
}

export class ApiError extends Error {
  constructor(message: string, readonly status: number) {
    super(message);
    this.name = "ApiError";
  }
}

const localApi = "http://127.0.0.1:8787/api/v1";
const productionApi = "https://biblestage.ekddigital.com/api/v1";

export const apiBase = (
  import.meta.env.VITE_API_BASE_URL || (import.meta.env.DEV ? localApi : productionApi)
).replace(/\/$/, "");

export async function getJson<T>(path: string): Promise<T> {
  const response = await requestJson(path);
  if (!response.ok) {
    throw new ApiError(await readErrorMessage(response), response.status);
  }
  return (await response.json()) as T;
}

async function requestJson(path: string): Promise<Response> {
  try {
    return await fetch(`${apiBase}${path}`);
  } catch (error) {
    const canFallbackToProduction =
      import.meta.env.DEV &&
      !import.meta.env.VITE_API_BASE_URL &&
      apiBase === localApi;

    if (!canFallbackToProduction) {
      throw error;
    }

    return fetch(`${productionApi}${path}`);
  }
}

async function readErrorMessage(response: Response): Promise<string> {
  try {
    const body: unknown = await response.json();
    if (isApiErrorBody(body) && typeof body.error?.message === "string") {
      return body.error.message;
    }
  } catch {
    // Keep the HTTP status visible when the response is not a JSON error body.
  }
  return `Request failed (${response.status})`;
}

function isApiErrorBody(body: unknown): body is ApiErrorBody {
  return typeof body === "object" && body !== null && "error" in body;
}
