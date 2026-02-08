<script setup lang="ts">
import { ref } from "vue";
import { storeToRefs } from "pinia";
import { usePetStore } from "@/stores";
import { usePets } from "@/composables";
import PetCard from "./PetCard.vue";

const store = usePetStore();
const { selectedPet, loading, error } = storeToRefs(store);
const { findPetByName } = usePets();

const searchName = ref("");

function onSearch() {
  if (searchName.value.trim()) {
    findPetByName(searchName.value.trim());
  }
}
</script>

<template>
  <div class="pet-search">
    <form class="search-form" @submit.prevent="onSearch">
      <div class="search-input-wrap">
        <svg class="search-icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
          <circle cx="11" cy="11" r="8" />
          <line x1="21" y1="21" x2="16.65" y2="16.65" />
        </svg>
        <input
          v-model="searchName"
          type="text"
          class="search-input"
          placeholder="Search by name..."
        />
      </div>
      <button type="submit" class="search-btn" :disabled="loading">
        {{ loading ? "Searching..." : "Search" }}
      </button>
    </form>

    <div v-if="loading" class="loading-shimmer">
      <div class="shimmer-card" />
    </div>
    <div v-else-if="error" class="error-callout">
      <span class="error-callout__icon">!</span>
      {{ error }}
    </div>
    <div v-else-if="selectedPet" class="search-result">
      <PetCard :pet="selectedPet" />
    </div>
  </div>
</template>

<style scoped>
.search-form {
  display: flex;
  gap: 0.75rem;
  align-items: stretch;
}

.search-input-wrap {
  position: relative;
  flex: 1;
}

.search-icon {
  position: absolute;
  left: 1rem;
  top: 50%;
  transform: translateY(-50%);
  width: 18px;
  height: 18px;
  color: var(--color-text-muted);
  pointer-events: none;
}

.search-input {
  width: 100%;
  padding: 0.85rem 1rem 0.85rem 2.75rem;
  font-size: 0.95rem;
  font-family: var(--font-sans);
  color: var(--color-text);
  background: var(--color-surface);
  border: 1px solid var(--color-border);
  border-radius: var(--radius-md);
  outline: none;
  transition: border-color var(--transition-fast), box-shadow var(--transition-fast);
  backdrop-filter: blur(12px);
}

.search-input::placeholder {
  color: var(--color-text-muted);
}

.search-input:focus {
  border-color: var(--color-border-focus);
  box-shadow: var(--glow-purple);
}

.search-btn {
  padding: 0.85rem 1.75rem;
  font-size: 0.9rem;
  font-weight: 600;
  font-family: var(--font-sans);
  color: #fff;
  background: var(--gradient-button);
  border: none;
  border-radius: var(--radius-md);
  cursor: pointer;
  transition: transform var(--transition-fast), box-shadow var(--transition-fast), opacity var(--transition-fast);
  white-space: nowrap;
}

.search-btn:hover:not(:disabled) {
  transform: translateY(-2px);
  box-shadow: var(--glow-purple);
  background: var(--gradient-button-hover);
}

.search-btn:active:not(:disabled) {
  transform: translateY(0);
}

.search-btn:disabled {
  opacity: 0.6;
  cursor: not-allowed;
}

/* Shimmer loading */
.loading-shimmer {
  margin-top: 1.25rem;
}

.shimmer-card {
  height: 100px;
  border-radius: var(--radius-lg);
  background: linear-gradient(
    90deg,
    var(--color-surface) 25%,
    rgba(255, 255, 255, 0.08) 50%,
    var(--color-surface) 75%
  );
  background-size: 200% 100%;
  animation: shimmer 1.5s ease-in-out infinite;
}

/* Error */
.error-callout {
  margin-top: 1.25rem;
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

/* Result */
.search-result {
  margin-top: 1.25rem;
  animation: fadeInUp 0.4s ease both;
}
</style>
