import { fetchAndValidate, BASE_URL } from "./client";
import { GetAllPetsResponseSchema, GetPetByNameResponseSchema } from "@/contracts";
import type { Pet } from "@/types";

// Mirrors: pet-api handlers (Go)
export interface PetApi {
  getAllPets(): Promise<Pet[]>;
  findPetByName(name: string): Promise<Pet | null>;
}

export const petApi: PetApi = {
  async getAllPets(): Promise<Pet[]> {
    return await fetchAndValidate("/pets", GetAllPetsResponseSchema);
  },

  async findPetByName(name: string): Promise<Pet | null> {
    const response = await fetch(`${BASE_URL}/pets/${encodeURIComponent(name)}`);
    if (response.status === 404) {
      return null;
    }
    if (!response.ok) {
      throw new Error(`API error: ${response.status} ${response.statusText}`);
    }
    const json: unknown = await response.json();
    return GetPetByNameResponseSchema.parse(json);
  },
};
