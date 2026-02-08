import { z } from "zod";

// These Zod schemas are the single source of truth for the API contract.
// TypeScript types are derived from these schemas.
// Contract tests validate real API responses against these schemas.

// Mirrors: petResponse struct in handlers.go
export const PetSchema = z.object({
  name: z.string(),
  age: z.number().int().nonnegative(),
});

// --- API response contracts ---

// GET /pets — returns a flat array
export const GetAllPetsResponseSchema = z.array(PetSchema);

// GET /pets/:name — returns a single pet object
export const GetPetByNameResponseSchema = PetSchema;
