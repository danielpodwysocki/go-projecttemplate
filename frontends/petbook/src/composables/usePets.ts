import { usePetStore } from "@/stores";
import type { PetApi } from "@/api";
import { petApi as defaultPetApi } from "@/api";

// Mirrors: PetService (Go) — orchestrates API calls and manages store state.
// Accepts an API implementation for testability (same pattern as Go repo injection).
export function usePets(api: PetApi = defaultPetApi) {
  const store = usePetStore();

  async function loadAllPets() {
    store.setLoading(true);
    store.setError(null);
    try {
      const pets = await api.getAllPets();
      store.setPets(pets);
    } catch (err) {
      store.setError(err instanceof Error ? err.message : "Failed to load pets");
    } finally {
      store.setLoading(false);
    }
  }

  async function findPetByName(name: string) {
    store.setLoading(true);
    store.setError(null);
    try {
      const pet = await api.findPetByName(name);
      store.setSelectedPet(pet);
    } catch (err) {
      store.setError(err instanceof Error ? err.message : "Failed to find pet");
    } finally {
      store.setLoading(false);
    }
  }

  return {
    loadAllPets,
    findPetByName,
  };
}
