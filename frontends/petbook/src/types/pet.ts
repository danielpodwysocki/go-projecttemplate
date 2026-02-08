import type { z } from "zod";
import type {
  PetSchema,
  GetAllPetsResponseSchema,
  GetPetByNameResponseSchema,
} from "@/contracts";

// All types derived from Zod contract schemas — never define these manually.

export type Pet = z.infer<typeof PetSchema>;

export type GetAllPetsResponse = z.infer<typeof GetAllPetsResponseSchema>;
export type GetPetByNameResponse = z.infer<typeof GetPetByNameResponseSchema>;
