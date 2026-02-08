<script setup lang="ts">
import { computed } from "vue";
import type { Pet } from "@/types";

const props = defineProps<{
  pet: Pet;
}>();

const AVATAR_COLORS: readonly [string, string][] = [
  ["#a855f7", "#7c3aed"],
  ["#06b6d4", "#0891b2"],
  ["#ec4899", "#db2777"],
  ["#f97316", "#ea580c"],
  ["#10b981", "#059669"],
  ["#6366f1", "#4f46e5"],
];

const initial = computed(() => props.pet.name.charAt(0).toUpperCase());

const DEFAULT_COLOR: [string, string] = ["#a855f7", "#7c3aed"];

const avatarGradient = computed(() => {
  const code = props.pet.name.charCodeAt(0) % AVATAR_COLORS.length;
  const [from, to] = AVATAR_COLORS[code] ?? DEFAULT_COLOR;
  return `linear-gradient(135deg, ${from}, ${to})`;
});

const ageLabel = computed(() =>
  props.pet.age === 1 ? "1 year old" : `${props.pet.age} years old`,
);
</script>

<template>
  <div class="card">
    <div class="card__avatar" :style="{ background: avatarGradient }">
      {{ initial }}
    </div>
    <h3 class="card__name">{{ pet.name }}</h3>
    <span class="card__age">{{ ageLabel }}</span>
  </div>
</template>

<style scoped>
.card {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 0.75rem;
  padding: 1.75rem 1.25rem;
  background: var(--color-surface);
  border: 1px solid var(--color-border);
  border-radius: var(--radius-lg);
  backdrop-filter: blur(16px);
  cursor: default;
  transition:
    transform var(--transition-med),
    box-shadow var(--transition-med),
    border-color var(--transition-med);
  animation: fadeInUp 0.5s ease both;
}

.card:hover {
  transform: translateY(-6px);
  box-shadow: var(--glow-purple-lg);
  border-color: var(--color-border-focus);
}

.card__avatar {
  width: 64px;
  height: 64px;
  border-radius: 50%;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 1.5rem;
  font-weight: 700;
  color: #fff;
  transition: transform var(--transition-med);
  text-shadow: 0 1px 2px rgba(0, 0, 0, 0.2);
}

.card:hover .card__avatar {
  transform: scale(1.1);
}

.card__name {
  font-size: 1.1rem;
  font-weight: 600;
  color: var(--color-text-heading);
  text-align: center;
}

.card__age {
  font-size: 0.8rem;
  font-weight: 500;
  color: var(--color-text-muted);
  background: rgba(168, 85, 247, 0.1);
  border: 1px solid rgba(168, 85, 247, 0.2);
  padding: 0.25rem 0.75rem;
  border-radius: var(--radius-full);
}
</style>
