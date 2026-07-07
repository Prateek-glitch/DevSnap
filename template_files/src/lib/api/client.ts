export const API_BASE = "/api/v1";

export interface DevSnapResponse<T> {
  success: boolean;
  data?: T;
  errors?: Array<{ code: string; message: string }>;
  execution_id?: string;
  timestamp: string;
}

export async function fetchApi<T>(endpoint: string, options?: RequestInit): Promise<T> {
  const url = `${API_BASE}${endpoint}`;
  
  // Debug Logging
  if (process.env.NODE_ENV === "development") {
    console.log(`[API] ${options?.method || 'GET'} ${url}`);
  }
  
  const response = await fetch(url, {
    ...options,
    headers: {
      "Content-Type": "application/json",
      ...(options?.headers || {}),
    },
  });

  const isJson = response.headers.get("content-type")?.includes("application/json");
  
  if (!response.ok) {
    let errorMsg = response.statusText;
    if (isJson) {
      try {
        const errorData = await response.json() as DevSnapResponse<unknown>;
        if (errorData.errors && errorData.errors.length > 0) {
          errorMsg = errorData.errors.map(e => e.message).join(", ");
        } else if (errorData.data && typeof errorData.data === 'string') {
          errorMsg = errorData.data;
        }
      } catch {
        // Fallback
      }
    }
    console.error(`[API ERROR] ${options?.method || 'GET'} ${url} - ${errorMsg}`);
    throw new Error(errorMsg);
  }

  if (isJson) {
    const json = await response.json() as DevSnapResponse<T>;
    if (json.success) {
      if (json.execution_id && json.data === undefined) {
        // Return execution_id as string if it's an accepted response
        return json.execution_id as unknown as T;
      }
      return (json.data !== undefined ? json.data : null) as T;
    } else {
      const errorMsg = json.errors?.map(e => e.message).join(", ") || "Unknown backend error";
      throw new Error(errorMsg);
    }
  }

  // Fallback for non-JSON or empty body
  return response.text() as unknown as T;
}
