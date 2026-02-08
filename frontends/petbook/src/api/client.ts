import type { ZodSchema } from "zod";

const BASE_URL = "http://localhost:3000";

// Validates response JSON against a Zod contract schema.
// This catches contract violations at runtime during development
// and is the same validation used in contract tests.
async function fetchAndValidate<T>(url: string, schema: ZodSchema<T>): Promise<T> {
  const response = await fetch(`${BASE_URL}${url}`);
  if (!response.ok) {
    throw new Error(`API error: ${response.status} ${response.statusText}`);
  }
  const json: unknown = await response.json();
  return schema.parse(json);
}

export { fetchAndValidate, BASE_URL };
