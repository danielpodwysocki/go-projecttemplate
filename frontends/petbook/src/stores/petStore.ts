import { ref } from "vue";
import { defineStore } from "pinia";
import type { Pet } from "@/types";

export const usePetStore = defineStore("pet", () => {
  const pets = ref<Pet[]>([]);
  const selectedPet = ref<Pet | null>(null);
  const loading = ref(false);
  const error = ref<string | null>(null);

  function setPets(newPets: Pet[]) {
    pets.value = newPets;
  }

  function setSelectedPet(pet: Pet | null) {
    selectedPet.value = pet;
  }

  function setLoading(state: boolean) {
    loading.value = state;
  }

  function setError(msg: string | null) {
    error.value = msg;
  }

  return {
    pets,
    selectedPet,
    loading,
    error,
    setPets,
    setSelectedPet,
    setLoading,
    setError,
  };
});
