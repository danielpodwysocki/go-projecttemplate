<script setup lang="ts">
import { onMounted } from "vue";
import { storeToRefs } from "pinia";
import { usePetStore } from "@/stores";
import { usePets } from "@/composables";
import PetCard from "./PetCard.vue";

const store = usePetStore();
const { pets, loading, error } = storeToRefs(store);
const { loadAllPets } = usePets();

onMounted(() => {
  loadAllPets();
});
</script>

<template>
  <div class="pet-list">
    <!-- Skeleton loading -->
    <div v-if="loading" class="pet-grid">
      <div v-for="n in 4" :key="n" class="skeleton-card">
        <div class="skeleton-avatar" />
        <div class="skeleton-lines">
          <div class="skeleton-line skeleton-line--name" />
          <div class="skeleton-line skeleton-line--age" />
        </div>
      </div>
    </div>

    <!-- Error -->
    <div v-else-if="error" class="error-callout">
      <span class="error-callout__icon">!</span>
      {{ error }}
    </div>

    <!-- Pet grid -->
    <template v-else>
      <div class="pet-grid">
        <PetCard
          v-for="(pet, i) in pets"
          :key="pet.name"
          :pet="pet"
          :style="{ animationDelay: `${i * 0.08}s` }"
        />
      </div>
      <p v-if="pets.length === 0" class="empty-state">No pets found.</p>
    </template>
  </div>
</template>

<style scoped>
.pet-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(200px, 1fr));
  gap: 1.25rem;
}

/* Skeleton cards */
.skeleton-card {
  padding: 1.5rem;
  border-radius: var(--radius-lg);
  background: var(--color-surface);
  border: 1px solid var(--color-border);
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 1rem;
}

.skeleton-avatar {
  width: 64px;
  height: 64px;
  border-radius: 50%;
  background: linear-gradient(
    90deg,
    rgba(255, 255, 255, 0.04) 25%,
    rgba(255, 255, 255, 0.08) 50%,
    rgba(255, 255, 255, 0.04) 75%
  );
  background-size: 200% 100%;
  animation: shimmer 1.5s ease-in-out infinite;
}

.skeleton-lines {
  width: 100%;
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 0.5rem;
}

.skeleton-line {
  height: 12px;
  border-radius: 6px;
  background: linear-gradient(
    90deg,
    rgba(255, 255, 255, 0.04) 25%,
    rgba(255, 255, 255, 0.08) 50%,
    rgba(255, 255, 255, 0.04) 75%
  );
  background-size: 200% 100%;
  animation: shimmer 1.5s ease-in-out infinite;
}

.skeleton-line--name {
  width: 70%;
}

.skeleton-line--age {
  width: 40%;
}

/* Error */
.error-callout {
  padding: 1rem 1.25rem;
  background: rgba(239, 68, 68, 0.1);
  border: 1px solid rgba(239, 68, 68, 0.25);
  border-radius: var(--radius-md);
  color: #fca5a5;
  font-size: 0.9rem;
  display: flex;
  align-items: center;
  gap: 0.75rem;
}

.error-callout__icon {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 24px;
  height: 24px;
  border-radius: 50%;
  background: rgba(239, 68, 68, 0.2);
  font-weight: 700;
  font-size: 0.8rem;
  flex-shrink: 0;
}

/* Empty state */
.empty-state {
  text-align: center;
  color: var(--color-text-muted);
  padding: 2rem;
  font-size: 0.95rem;
}
</style>
