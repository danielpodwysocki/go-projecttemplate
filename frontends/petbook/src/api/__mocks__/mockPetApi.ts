import type { PetApi } from "@/api/petApi";
import type { Pet } from "@/types";

// Mirrors: mock data from Go MockDogRepository + MockCatRepository
const mockPets: Pet[] = [
  { name: "Rex", age: 3 },
  { name: "Buddy", age: 5 },
  { name: "Whiskers", age: 2 },
  { name: "Luna", age: 4 },
];

export const mockPetApi: PetApi = {
  async getAllPets(): Promise<Pet[]> {
    return mockPets;
  },

  async findPetByName(name: string): Promise<Pet | null> {
    return mockPets.find((p) => p.name === name) ?? null;
  },
};
